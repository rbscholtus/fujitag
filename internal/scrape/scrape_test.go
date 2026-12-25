package scrape

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rbscholtus/fujitag/internal/fetch"
	"github.com/rbscholtus/fujitag/internal/recipe"
)

func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestListingLinks(t *testing.T) {
	links, err := ListingLinks(readTestdata(t, "listing.html"), "https://fujixweekly.com/fujifilm-x-trans-v-recipes/")
	if err != nil {
		t.Fatal(err)
	}
	want := []Link{
		{"https://fujixweekly.com/2023/10/24/kodak-gold-200-fujifilm-x-t5-x-trans-v-film-simulation-recipe/", "Kodak Gold 200"},
		{"https://fujixweekly.com/2024/03/27/pro-negative-160c-fujifilm-x100vi-film-simulation-recipe/", "PRO Negative 160C"},
		{"https://fujixweekly.com/2024/05/01/two-recipes-on-one-page/", "Two Recipes"},
	}
	if len(links) != len(want) {
		t.Fatalf("got %d links %v, want %d", len(links), links, len(want))
	}
	for i := range want {
		if links[i] != want[i] {
			t.Errorf("link %d = %+v, want %+v", i, links[i], want[i])
		}
	}
}

func TestParseArticle(t *testing.T) {
	art, err := ParseArticle(readTestdata(t, "kodak-gold-200.html"))
	if err != nil {
		t.Fatal(err)
	}
	if art.Title != "Kodak Gold 200 — Fujifilm X-T5 (X-Trans V) Film Simulation Recipe" {
		t.Errorf("title = %q", art.Title)
	}
	text := strings.Join(art.Lines, "\n")
	for _, want := range []string{"\nFilm Simulation: Classic Chrome\n", "\nWhite Balance: Daylight, +4 Red & -5 Blue\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("text lacks %q:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"Share buttons", "Highlight: -9"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("text contains %q", unwanted)
		}
	}
}

func TestCleanName(t *testing.T) {
	tests := map[string]string{
		"Kodak Gold 200 — Fujifilm X-T5 (X-Trans V) Film Simulation Recipe":                                        "Kodak Gold 200",
		"PRO Negative 160C — Fujifilm X100VI Film Simulation Recipe":                                               "PRO Negative 160C",
		"Fujicolor Super HG v2 — Fujifilm X-T5 (X-Trans V) Film Simulation Recipe":                                 "Fujicolor Super HG v2",
		"Fujifilm X-Trans IV (X-Pro3, X100V, X-T4, X-S10 & X-E4) Film Simulation Recipe: Fujicolor NPS 160 Pulled": "Fujicolor NPS 160 Pulled",
		"Fujifilm X-Trans IV Film Simulation Recipe: Reggie’s Portra":                                              "Reggie’s Portra",
		"Expired ECN-2 100T — Fujifilm X-Trans IV & X-Trans V Film Simulation Recipe":                              "Expired ECN-2 100T",
		"Kodak Gold 200":                    "Kodak Gold 200",
		"“Reggie's Portra”":                 "Reggie's Portra",
		"Fujicolor Pro 160NS Pulled -1":     "Fujicolor Pro 160NS Pulled -1",
		"CineStill 800T: A Fujifilm Recipe": "CineStill 800T",
	}
	for in, want := range tests {
		if got := CleanName(in); got != want {
			t.Errorf("CleanName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseExtras(t *testing.T) {
	in := "# comment\n\nhttps://fujixweekly.com/2022/06/11/reggies-portra/ | Reggie's Portra\nhttps://fujixweekly.com/2021/05/30/nps/\n"
	got, err := ParseExtras(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "Reggie's Portra" || got[1].Name != "" || got[1].URL != "https://fujixweekly.com/2021/05/30/nps/" {
		t.Errorf("got %+v", got)
	}
	if _, err := ParseExtras(strings.NewReader("not a url\n")); err == nil {
		t.Error("want an error for a line that isn't a URL")
	}
}

// fakeSite serves the testdata pages under fujixweekly.com-style paths and
// counts requests per path.
func fakeSite(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	pages := map[string]string{
		"/fujifilm-x-trans-v-recipes/": "listing.html",
		"/2023/10/24/kodak-gold-200-fujifilm-x-t5-x-trans-v-film-simulation-recipe/": "kodak-gold-200.html",
		"/2024/05/01/two-recipes-on-one-page/":                                       "two-recipes.html",
		"/2022/06/11/extra-page/":                                                    "kodak-gold-200.html",
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /wp-admin/\n"))
			return
		}
		name, ok := pages[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(readTestdata(t, name))
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

func TestRun(t *testing.T) {
	srv, hits := fakeSite(t)
	// The pages link to fujixweekly.com; the transport sends those requests
	// to the fake site.
	client := fetch.New(fetch.Options{Delay: time.Millisecond, Backoff: time.Millisecond, Retries: -1, Transport: rewrite(srv.URL)})
	cache := t.TempDir()
	opts := Options{
		Listings: []string{"https://fujixweekly.com/fujifilm-x-trans-v-recipes/"},
		Extras:   []Extra{{URL: "https://fujixweekly.com/2022/06/11/extra-page/", Name: "Extra Gold"}},
		CacheDir: cache,
		Client:   client,
	}
	res, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}

	names := map[string]bool{}
	for _, r := range res.Recipes {
		names[r.Name] = true
	}
	for _, want := range []string{"Kodak Gold 200", "Extra Gold", "Fujicolor Pro 160NS Pulled -1", "Fujicolor Pro 160NS Pulled -2"} {
		if !names[want] {
			t.Errorf("missing recipe %q; got %v", want, names)
		}
	}
	if len(res.Pages) != 4 {
		t.Errorf("pages = %d, want 4 (3 listed + 1 extra)", len(res.Pages))
	}
	var failed int
	for _, p := range res.Pages {
		if p.Err != "" {
			failed++
		}
	}
	if failed != 1 { // PRO Negative 160C isn't served by the fake site
		t.Errorf("failed pages = %d, want 1", failed)
	}

	report := res.Report()
	for _, want := range []string{
		"## Failed articles (1)", "## Articles with several recipes (1)", "Extra Gold [X-Trans V] = Kodak Gold 200 [X-Trans V]",
		"## All recipes (4)", "| Extra Gold | Classic Chrome | X-Trans V | <https://fujixweekly.com/2022/06/11/extra-page/> |",
		"| Fujicolor Pro 160NS Pulled -1 | Pro Neg. Hi | X-Trans V |",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}

	// A second run reads the articles from the cache; only robots.txt, the
	// listing and the missing article are requested again.
	before := hits.Load()
	opts.Client = fetch.New(fetch.Options{Delay: time.Millisecond, Backoff: time.Millisecond, Retries: -1, Transport: rewrite(srv.URL)})
	if _, err := Run(context.Background(), opts); err != nil {
		t.Fatal(err)
	}
	if n := hits.Load() - before; n != 3 {
		t.Errorf("second run made %d requests, want 3", n)
	}

	// Offline uses the cache only.
	opts.Offline, opts.Client = true, nil
	res, err = Run(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Recipes) != 4 {
		t.Errorf("offline: %d recipes, want 4", len(res.Recipes))
	}
}

// rewrite sends every request to the test server, keeping the path.
func rewrite(target string) http.RoundTripper {
	return roundTripFunc(func(r *http.Request) (*http.Response, error) {
		r2 := r.Clone(r.Context())
		r2.URL.Scheme = "http"
		r2.URL.Host = strings.TrimPrefix(target, "http://")
		r2.Host = r2.URL.Host
		return http.DefaultTransport.RoundTrip(r2)
	})
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestVariantsAndMerge(t *testing.T) {
	block := func(fxBlue string) string {
		return "Film Simulation: Classic Chrome\nGrain Effect: Weak, Small\nColor Chrome Effect: Off\nColor Chrome FX Blue: " + fxBlue +
			"\nWhite Balance: 4350K, +6 Red & -8 Blue\nDynamic Range: DR-P Strong\nColor: +4\nSharpness: -2\nClarity: -3\n"
	}
	text := "Intro text.\n\nVibrant Arizona (X-Trans V)\n\nA caption – Buckeye, AZ – Fujifilm X-T5\n\n" + block("Weak") +
		"\nExample photographs:\n\nVibrant Arizona (X-Trans IV)\n\n" + block("Strong") +
		"\nIndoor Angouleme (X-Trans V)\n\n" + strings.Replace(block("Weak"), "Classic Chrome", "Nostalgic Neg.", 1)
	art := &Article{Title: "Getting a Wes Anderson Look", Lines: strings.Split(text, "\n")}

	found := variantsFrom(art, "", "Vibrant Arizona", "https://fujixweekly.com/wes/", "listing", []string{"X-Trans V"})
	if len(found) != 3 || found[0].Name != "Vibrant Arizona" || found[1].Name != "Vibrant Arizona" || found[2].Name != "Indoor Angouleme" {
		t.Fatalf("found = %+v", found)
	}
	if !reflect.DeepEqual(found[1].Variant.Sensors, []string{"X-Trans IV"}) {
		t.Errorf("heading sensor not used: %v", found[1].Variant.Sensors)
	}

	// The same recipe from another article, for X-Trans IV with identical
	// settings, and with a curly apostrophe variant of a name.
	other := Found{Name: "VIBRANT  Arizona", Variant: &recipe.Variant{
		Sensors: []string{"X-Trans III"}, URL: "https://fujixweekly.com/other/", Settings: found[1].Variant.Settings,
	}}
	recipes := Merge(append(found, other))
	if got := names(recipes); !reflect.DeepEqual(got, []string{"Indoor Angouleme", "Vibrant Arizona"}) {
		t.Fatalf("recipes = %v", got)
	}
	va := recipes[1]
	if len(va.Variants) != 2 {
		t.Fatalf("Vibrant Arizona has %d variants, want 2 (identical settings merged)", len(va.Variants))
	}
	if !reflect.DeepEqual(va.Variants[0].Sensors, []string{"X-Trans V"}) || va.Variants[0].ColorChromeFXBlue[0] != "Weak" {
		t.Errorf("first variant should be the X-Trans V one: %+v", va.Variants[0])
	}
	if !reflect.DeepEqual(va.Variants[1].Sensors, []string{"X-Trans IV", "X-Trans III"}) {
		t.Errorf("merged sensors = %v", va.Variants[1].Sensors)
	}
	if !reflect.DeepEqual(va.SensorList(), []string{"X-Trans V", "X-Trans IV", "X-Trans III"}) {
		t.Errorf("SensorList = %v", va.SensorList())
	}
}

// A setting given per sensor: one variant per sensor, merged into one recipe
// with an X-Trans V and an X-Trans IV variant.
func TestVariantsPerSensor(t *testing.T) {
	text := "Film Simulation: Classic Chrome\nGrain Effect: Weak, Small\nColor Chrome Effect: Strong\n" +
		"Color Chrome FX Blue: Strong (X-Trans IV), Weak (X-Trans V)\nWhite Balance: 6300K, +2 Red & -4 Blue\n" +
		"Dynamic Range: DR400\nColor: +2\nSharpness: -2\nClarity: -3\n"
	art := &Article{Title: "Classic Color — Fujifilm X-T5 (X-Trans V) and X-E4 (X-Trans IV) Film Simulation Recipe", Lines: strings.Split(text, "\n")}
	found := variantsFrom(art, "", "", "https://fujixweekly.com/classic-color/", "listing", nil)
	if len(found) != 2 {
		t.Fatalf("found %d variants, want 2: %+v", len(found), found)
	}
	r := Merge(found)
	if len(r) != 1 || len(r[0].Variants) != 2 {
		t.Fatalf("merged: %+v", r)
	}
	v, iv := r[0].Variants[0], r[0].Variants[1]
	if !reflect.DeepEqual(v.Sensors, []string{"X-Trans V"}) || v.ColorChromeFXBlue[0] != "Weak" ||
		!reflect.DeepEqual(iv.Sensors, []string{"X-Trans IV"}) || iv.ColorChromeFXBlue[0] != "Strong" {
		t.Errorf("variants: %+v / %+v", v, iv)
	}
	// A sensor the page names but no line does keeps the alternatives.
	art.Title += " for X-Trans III too"
	found = variantsFrom(art, "", "", "u", "listing", nil)
	if len(found) != 3 || !reflect.DeepEqual(found[2].Variant.Sensors, []string{"X-Trans III"}) || len(found[2].Variant.ColorChromeFXBlue) != 2 {
		t.Errorf("rest: %+v", found)
	}
}

func TestMergeCurlyQuotes(t *testing.T) {
	a := Found{Name: "Reggie's Portra", Variant: &recipe.Variant{Sensors: []string{"X-Trans IV"}, Color: []int{2}}}
	b := Found{Name: "Reggie’s Portra", Variant: &recipe.Variant{Sensors: []string{"X-Trans V"}, Color: []int{1}}}
	recipes := Merge([]Found{a, b})
	if len(recipes) != 1 || len(recipes[0].Variants) != 2 || recipes[0].Name != "Reggie’s Portra" {
		t.Errorf("got %+v", recipes)
	}
}

func names(rs []*recipe.Recipe) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.Name
	}
	return out
}

// Recipes with D-Range Priority have no highlight or shadow; that's not missing.
func TestMissingWithDRangePriority(t *testing.T) {
	r := &recipe.Settings{DRangePriority: []string{"Strong"}}
	for _, m := range missing(r) {
		if m == "highlight" || m == "shadow" {
			t.Errorf("missing = %v", missing(r))
		}
	}
}

func TestSplitTitleAndLocalNames(t *testing.T) {
	if got := splitTitle("Expired Slide + Expired Slide v2", 2); !reflect.DeepEqual(got, []string{"Expired Slide", "Expired Slide v2"}) {
		t.Errorf("splitTitle = %v", got)
	}
	if got := splitTitle("KodaNeg VC & NC", 2); got != nil {
		t.Errorf("splitTitle split a one-word part: %v", got)
	}

	block := "Film Simulation: Provia\nDynamic Range: DR400\nHighlight: -1\nShadow: +1\nColor: +2\nClarity: 0\n"
	page := func(title string) *Article {
		return &Article{Title: title, Lines: strings.Split("Exposure 1\n\n"+block+"\nText.\n\nExposure 2\n\n"+block, "\n")}
	}
	a := variantsFrom(page("Bleach Bypass"), "", "", "https://fujixweekly.com/a/", "listing", nil)
	b := variantsFrom(page("Split-Toned B&W"), "", "", "https://fujixweekly.com/b/", "listing", nil)
	if a[0].Name != "Bleach Bypass #1" || !a[0].Local {
		t.Errorf("generic headings should give local numbered names: %+v", a[0])
	}
	if recipes := Merge(append(a, b...)); len(recipes) != 4 {
		t.Errorf("local names from different articles merged: %v", names(recipes))
	}

	two := variantsFrom(page("Two Fujifilm X-Trans IV Film Simulation Recipes: Expired Slide + Expired Slide v2"), "", "", "u", "listing", nil)
	if two[0].Name != "Expired Slide" || two[1].Name != "Expired Slide v2" {
		t.Errorf("names from title = %q, %q", two[0].Name, two[1].Name)
	}
}

func TestCleanNameCameras(t *testing.T) {
	if got := CleanName("Pushed CineStill 800T (X100V + X-Pro3)"); got != "Pushed CineStill 800T" {
		t.Errorf("CleanName = %q", got)
	}
}

// A name in extra-urls.txt for an article that is on a listing replaces the
// article's name (spelling fixes), without reading the article twice.
func TestRunExtraRenamesListed(t *testing.T) {
	srv, _ := fakeSite(t)
	opts := Options{
		Listings: []string{"https://fujixweekly.com/fujifilm-x-trans-v-recipes/"},
		Extras:   []Extra{{URL: "https://fujixweekly.com/2023/10/24/kodak-gold-200-fujifilm-x-t5-x-trans-v-film-simulation-recipe/", Name: "Kodak Gold 200 Fixed"}},
		Skip:     []string{"https://fujixweekly.com/2024/05/01/two-recipes-on-one-page"},
		CacheDir: t.TempDir(),
		Client:   fetch.New(fetch.Options{Delay: time.Millisecond, Backoff: time.Millisecond, Retries: -1, Transport: rewrite(srv.URL)}),
	}
	res, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(res.Recipes); !reflect.DeepEqual(got, []string{"Kodak Gold 200 Fixed"}) {
		t.Errorf("recipes = %v (want the renamed one, and the skipped page left out)", got)
	}
	if len(res.Pages) != 2 { // Kodak Gold + PRO Negative 160C (not served); two-recipes skipped
		t.Errorf("pages = %d, want 2", len(res.Pages))
	}
}
