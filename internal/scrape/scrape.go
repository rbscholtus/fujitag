// Package scrape builds the recipe list from Fuji X Weekly: it reads listing
// pages for article links, fetches each article politely (cached on disk),
// and parses the recipe settings. See docs/usage.md, "fujitag scrape".
package scrape

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/rbscholtus/fujitag/internal/fetch"
	"github.com/rbscholtus/fujitag/internal/recipe"
)

// DefaultListings are the recipe indexes read by default: X-Trans V (X-T5,
// X-H2, X100VI, ...) and X-Trans IV (X-T4, X-Pro3, X100V, ...), whose
// recipes many photos on newer cameras were also taken with.
var DefaultListings = []string{
	"https://fujixweekly.com/fujifilm-x-trans-v-recipes/",
	"https://fujixweekly.com/fujifilm-x-trans-iv-recipes/",
}

// Getter is the part of *fetch.Client the scraper uses.
type Getter interface {
	Get(ctx context.Context, rawURL string) (*fetch.Response, error)
	Allowed(ctx context.Context, rawURL string) (bool, error)
}

// Extra is an article to read in addition to the listing pages, from
// extra-urls.txt. Name overrides the article title when set.
type Extra struct {
	URL  string
	Name string
}

// Options configures Run.
type Options struct {
	Listings []string // listing pages; their article links are read
	Extras   []Extra  // more articles, e.g. X-Trans IV recipes used on the X-T5
	Skip     []string // articles never to read, e.g. ones whose recipes you don't want
	CacheDir string   // where article HTML is kept between runs
	Refresh  bool     // fetch articles again even if cached
	Offline  bool     // never fetch; use only the cache (listings too)
	Limit    int      // read at most this many articles (0 = all), for trying things out
	Client   Getter
	Logf     func(format string, args ...any)
}

// Found is one recipe variant as found on a page, with the name it had there.
type Found struct {
	Name    string
	Local   bool // a numbered name made up for this page; never merged with other articles
	Variant *recipe.Variant
}

// Page is the outcome for one article.
type Page struct {
	URL    string
	Title  string // article title
	Source string // "listing" or "extra"
	Cached bool
	Found  []Found
	Err    string
}

// Result is what a scrape produced.
type Result struct {
	Time     time.Time
	Listings []string
	Pages    []*Page
	Recipes  []*recipe.Recipe // all pages, merged by name, sorted by name
}

// Run reads the listing pages and articles and parses the recipes. Fetch and
// parse problems are recorded per page; only a failure to read any listing
// page is returned as an error.
func Run(ctx context.Context, opts Options) (*Result, error) {
	logf := opts.Logf
	if logf == nil {
		logf = func(string, ...any) {}
	}
	if opts.CacheDir != "" {
		if err := os.MkdirAll(opts.CacheDir, 0o755); err != nil {
			return nil, fmt.Errorf("cache dir: %w", err)
		}
	}
	res := &Result{Time: time.Now(), Listings: opts.Listings}

	type item struct {
		url, title, name, source string
		sensors                  []string // from the listing pages it is on
	}
	var items []item
	seen := map[string]bool{}
	listingOK := len(opts.Listings) == 0
	for _, l := range opts.Listings {
		body, _, err := get(ctx, opts, l, !opts.Offline)
		if err != nil {
			logf("listing %s: %v", l, err)
			continue
		}
		links, err := ListingLinks(body, l)
		if err != nil {
			logf("listing %s: %v", l, err)
			continue
		}
		listingOK = true
		logf("listing %s: %d articles", l, len(links))
		listSensors := recipe.SensorsIn(l)
		for _, ln := range links {
			if !seen[ln.URL] {
				seen[ln.URL] = true
				items = append(items, item{url: ln.URL, title: ln.Title, source: "listing", sensors: listSensors})
				continue
			}
			for i := range items {
				if items[i].url == ln.URL {
					items[i].sensors = recipe.MergeSensors(items[i].sensors, listSensors)
				}
			}
		}
	}
	if !listingOK {
		return nil, errors.New("no listing page could be read")
	}
	for _, e := range opts.Extras {
		u := e.URL
		if !strings.HasSuffix(u, "/") {
			u += "/"
		}
		if seen[u] {
			for i := range items {
				if items[i].url == u && e.Name != "" {
					items[i].name = e.Name
				}
			}
			continue
		}
		seen[u] = true
		items = append(items, item{url: u, name: e.Name, source: "extra"})
	}
	if len(opts.Skip) > 0 {
		skip := map[string]bool{}
		for _, u := range opts.Skip {
			skip[strings.TrimSuffix(u, "/")+"/"] = true
		}
		items = slices.DeleteFunc(items, func(it item) bool { return skip[it.url] })
	}
	if opts.Limit > 0 && len(items) > opts.Limit {
		items = items[:opts.Limit]
	}

	for i, it := range items {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		p := &Page{URL: it.url, Source: it.source}
		res.Pages = append(res.Pages, p)

		body, cached, err := get(ctx, opts, it.url, opts.Refresh)
		p.Cached = cached
		if err != nil {
			p.Err = err.Error()
			logf("[%d/%d] %s: %v", i+1, len(items), it.url, err)
			continue
		}
		art, err := ParseArticle(body)
		if err != nil {
			p.Err = err.Error()
			continue
		}
		p.Title = art.Title
		p.Found = variantsFrom(art, it.name, it.title, it.url, it.source, it.sensors)
		state := "fetched"
		if cached {
			state = "cached"
		}
		logf("[%d/%d] %s (%s): %d recipe(s)", i+1, len(items), CleanName(cmp.Or(it.title, art.Title)), state, len(p.Found))
	}

	var all []Found
	for _, p := range res.Pages {
		all = append(all, p.Found...)
	}
	res.Recipes = Merge(all)
	return res, nil
}

// variantsFrom turns the recipe blocks of one article into variants.
//
// Names: one block takes the article's name. Several blocks take the heading
// above each; if headings are missing and the title lists exactly that many
// names ("Expired Slide + Expired Slide v2"), those, in order; otherwise the
// article name numbered ("... #2"), marked as local so it never merges with
// another article.
//
// Sensors: those the block's heading names ("(X-Trans IV)", a camera list),
// else those the article title and URL name plus the listing pages the
// article is on.
func variantsFrom(art *Article, name, linkTitle, u, source string, listSensors []string) []Found {
	blocks := recipe.ParseLines(art.Lines)
	base := name
	if base == "" {
		base = CleanName(cmp.Or(linkTitle, art.Title))
	}
	pageSensors := recipe.MergeSensors(recipe.SensorsIn(art.Title+" "+linkTitle+" "+u), listSensors)

	var titled []string
	if len(blocks) > 1 && name == "" {
		titled = splitTitle(CleanName(art.Title), len(blocks))
		if titled == nil {
			titled = splitTitle(base, len(blocks))
		}
	}

	out := make([]Found, 0, len(blocks))
	for i, b := range blocks {
		f := Found{Name: base}
		if len(blocks) > 1 {
			switch {
			case b.Heading != "":
				f.Name = CleanName(b.Heading)
			case titled != nil:
				f.Name = titled[i]
			default:
				f.Name, f.Local = fmt.Sprintf("%s #%d", base, i+1), true
			}
		}
		sensors := pageSensors
		if len(b.Sensors) > 0 {
			sensors = b.Sensors
		}
		// A setting given per sensor: a variant per sensor, and one with
		// the block's own settings for the sensors no line names.
		var named []string
		for _, ps := range b.PerSensor {
			g := f
			g.Variant = &recipe.Variant{Sensors: ps.Sensors, URL: u, Source: source, Settings: *ps.Settings}
			out = append(out, g)
			named = append(named, ps.Sensors...)
		}
		rest := slices.DeleteFunc(slices.Clone(sensors), func(s string) bool { return slices.Contains(named, s) })
		if len(b.PerSensor) > 0 && len(rest) == 0 {
			continue
		}
		f.Variant = &recipe.Variant{Sensors: rest, URL: u, Source: source, Settings: *b.Settings}
		out = append(out, f)
	}
	return out
}

// splitTitle splits "A + B" or "A & B" into n names, or returns nil. Every
// part must have at least two words, so "KodaNeg VC & NC" isn't split.
func splitTitle(title string, n int) []string {
	for _, sep := range []string{" + ", " & ", " and "} {
		parts := strings.Split(title, sep)
		if len(parts) != n {
			continue
		}
		ok := true
		for i, p := range parts {
			parts[i] = strings.TrimSpace(p)
			if len(strings.Fields(parts[i])) < 2 {
				ok = false
			}
		}
		if ok {
			return parts
		}
	}
	return nil
}

// Merge groups variants by recipe name into recipes, sorted by name. Names
// are compared without case, curly quotes or extra spaces, so "Reggie's
// Portra" and "Reggie’s Portra" are one recipe. Variants with identical
// settings become one, with their sensors combined. The recipe takes the name
// of its newest-sensor variant.
func Merge(found []Found) []*recipe.Recipe {
	byKey := map[string]*recipe.Recipe{}
	var order []string
	for _, f := range found {
		k := foundKey(f)
		r, ok := byKey[k]
		if !ok {
			r = &recipe.Recipe{Name: f.Name}
			byKey[k] = r
			order = append(order, k)
		}
		if same := slices.IndexFunc(r.Variants, func(v *recipe.Variant) bool {
			return Fingerprint(&v.Settings) == Fingerprint(&f.Variant.Settings)
		}); same >= 0 {
			r.Variants[same].Sensors = recipe.MergeSensors(r.Variants[same].Sensors, f.Variant.Sensors)
			continue
		}
		r.Variants = append(r.Variants, f.Variant)
	}

	out := make([]*recipe.Recipe, 0, len(order))
	for _, k := range order {
		r := byKey[k]
		slices.SortStableFunc(r.Variants, func(a, b *recipe.Variant) int {
			return cmp.Compare(newest(a.Sensors), newest(b.Sensors))
		})
		for _, f := range found {
			if foundKey(f) == k && f.Variant == r.Variants[0] {
				r.Name = f.Name
				break
			}
		}
		out = append(out, r)
	}
	slices.SortStableFunc(out, func(a, b *recipe.Recipe) int {
		return cmp.Compare(recipe.NameKey(a.Name), recipe.NameKey(b.Name))
	})
	return out
}

// newest ranks a sensor list by its newest sensor: 0 for X-Trans V, higher
// for older ones, highest for none.
func newest(sensors []string) int {
	for i, s := range recipe.Sensors {
		if slices.Contains(sensors, s) {
			return i
		}
	}
	return len(recipe.Sensors)
}

// foundKey is the merge key: the name, plus the article for local names.
func foundKey(f Found) string {
	if f.Local {
		return recipe.NameKey(f.Name) + " " + f.Variant.URL
	}
	return recipe.NameKey(f.Name)
}

// get returns the page body, from the cache unless fresh is set.
func get(ctx context.Context, opts Options, rawURL string, fresh bool) (body []byte, cached bool, err error) {
	path := ""
	if opts.CacheDir != "" {
		path = CachePath(opts.CacheDir, rawURL)
		if !fresh || opts.Offline {
			if b, err := os.ReadFile(path); err == nil {
				return b, true, nil
			}
		}
	}
	if opts.Offline {
		return nil, false, errors.New("not in cache (offline)")
	}
	if opts.Client == nil {
		return nil, false, errors.New("no HTTP client")
	}
	ok, err := opts.Client.Allowed(ctx, rawURL)
	if err != nil {
		return nil, false, err
	}
	if !ok {
		return nil, false, errors.New("disallowed by robots.txt")
	}
	resp, err := opts.Client.Get(ctx, rawURL)
	if err != nil {
		return nil, false, err
	}
	if path != "" {
		if err := os.WriteFile(path, resp.Body, 0o600); err != nil {
			return nil, false, fmt.Errorf("write cache: %w", err)
		}
	}
	return resp.Body, false, nil
}

// CachePath is where the page of a URL is saved in the cache folder dir.
func CachePath(dir, rawURL string) string { return filepath.Join(dir, cacheName(rawURL)) }

// cacheName maps a URL to a file name: the path with "/" as "_".
func cacheName(rawURL string) string {
	u, err := url.Parse(rawURL)
	p := rawURL
	if err == nil {
		p = strings.Trim(u.Path, "/")
	}
	if p == "" {
		p = "index"
	}
	return strings.NewReplacer("/", "_", ":", "_", "?", "_").Replace(p) + ".html"
}

// ParseExtras reads extra-urls.txt: one URL per line, optionally followed by
// "| Recipe name". Blank lines and lines starting with # are ignored.
func ParseExtras(r io.Reader) ([]Extra, error) {
	var out []Extra
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		u, name, _ := strings.Cut(line, "|")
		u, name = strings.TrimSpace(u), strings.TrimSpace(name)
		if pu, err := url.Parse(u); err != nil || pu.Scheme == "" || pu.Host == "" {
			return nil, fmt.Errorf("line %d: not a URL: %q", n, u)
		}
		out = append(out, Extra{URL: u, Name: name})
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read extras: %w", err)
	}
	return out, nil
}
