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

// DefaultListing is the X-Trans V recipe index (X-T5, X-H2, X100VI, ...).
const DefaultListing = "https://fujixweekly.com/fujifilm-x-trans-v-recipes/"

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
	CacheDir string   // where article HTML is kept between runs
	Refresh  bool     // fetch articles again even if cached
	Offline  bool     // never fetch; use only the cache (listings too)
	Limit    int      // read at most this many articles (0 = all), for trying things out
	// Sensor keeps, on pages that give a recipe in versions for several
	// sensor generations, only the version for this one (e.g. "X-Trans V").
	// Empty keeps all versions.
	Sensor string
	Client Getter
	Logf   func(format string, args ...any)
}

// Page is the outcome for one article.
type Page struct {
	URL     string
	Title   string // article title
	Source  string // "listing" or "extra"
	Cached  bool
	Recipes []*recipe.Recipe
	Skipped []string // versions for other sensors, as "Name (X-Trans IV)"
	Err     string
}

// Result is what a scrape produced.
type Result struct {
	Time     time.Time
	Listings []string
	Pages    []*Page
	Recipes  []*recipe.Recipe // all pages, sorted by name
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
		for _, ln := range links {
			if !seen[ln.URL] {
				seen[ln.URL] = true
				items = append(items, item{url: ln.URL, title: ln.Title, source: "listing"})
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
		p.Recipes, p.Skipped = recipesFrom(art, it.name, it.title, it.url, it.source, opts.Sensor)
		state := "fetched"
		if cached {
			state = "cached"
		}
		logf("[%d/%d] %s (%s): %d recipe(s)", i+1, len(items), CleanName(cmp.Or(it.title, art.Title)), state, len(p.Recipes))
		res.Recipes = append(res.Recipes, p.Recipes...)
	}

	slices.SortStableFunc(res.Recipes, func(a, b *recipe.Recipe) int {
		return cmp.Or(
			cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)),
			cmp.Compare(a.URL, b.URL),
		)
	})
	return res, nil
}

// recipesFrom names the recipe blocks of one article. On a page with versions
// for several sensor generations, only the one for sensor is kept (when the
// page has it); the others are returned as skipped. Several recipes on one
// page are named after the heading above each, or numbered.
func recipesFrom(art *Article, name, linkTitle, u, source, sensor string) (recipes []*recipe.Recipe, skipped []string) {
	blocks := recipe.ParseLines(art.Lines)
	if sensor != "" && slices.ContainsFunc(blocks, func(b recipe.Block) bool { return strings.EqualFold(b.Sensor, sensor) }) {
		kept := blocks[:0:0]
		for _, b := range blocks {
			if b.Sensor == "" || strings.EqualFold(b.Sensor, sensor) {
				kept = append(kept, b)
				continue
			}
			skipped = append(skipped, fmt.Sprintf("%s (%s)", cmp.Or(b.Heading, "unnamed"), b.Sensor))
		}
		blocks = kept
	}

	base := name
	if base == "" {
		base = CleanName(cmp.Or(linkTitle, art.Title))
	}
	names := make([]string, len(blocks))
	count := map[string]int{}
	for i, b := range blocks {
		names[i] = base
		if len(blocks) > 1 {
			names[i] = cmp.Or(CleanName(b.Heading), fmt.Sprintf("%s #%d", base, i+1))
		}
		count[names[i]]++
	}
	seen := map[string]int{}
	for i, b := range blocks {
		r := b.Recipe
		r.URL, r.Source, r.Name = u, source, names[i]
		if count[names[i]] > 1 {
			seen[names[i]]++
			r.Name = fmt.Sprintf("%s #%d", names[i], seen[names[i]])
		}
		recipes = append(recipes, r)
	}
	return recipes, skipped
}

// get returns the page body, from the cache unless fresh is set.
func get(ctx context.Context, opts Options, rawURL string, fresh bool) (body []byte, cached bool, err error) {
	path := ""
	if opts.CacheDir != "" {
		path = filepath.Join(opts.CacheDir, cacheName(rawURL))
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
