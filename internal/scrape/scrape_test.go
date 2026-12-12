package scrape

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
		"## Failed articles (1)", "## Articles with several recipes (1)", "Extra Gold = Kodak Gold 200",
		"## All recipes (4)", "| Extra Gold | Classic Chrome | extra | <https://fujixweekly.com/2022/06/11/extra-page/> |",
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

func TestRecipesFromSensorVersions(t *testing.T) {
	block := func(fxBlue string) string {
		return "Film Simulation: Classic Chrome\nGrain Effect: Weak, Small\nColor Chrome Effect: Off\nColor Chrome FX Blue: " + fxBlue +
			"\nWhite Balance: 4350K, +6 Red & -8 Blue\nDynamic Range: DR-P Strong\nColor: +4\nSharpness: -2\nClarity: -3\n"
	}
	text := "Intro text.\n\nVibrant Arizona (X-Trans V)\n\nA caption – Buckeye, AZ – Fujifilm X-T5\n\n" + block("Weak") +
		"\nExample photographs:\n\nVibrant Arizona (X-Trans IV)\n\n" + block("Strong") +
		"\nIndoor Angouleme (X-Trans V)\n\n" + strings.Replace(block("Weak"), "Classic Chrome", "Nostalgic Neg.", 1)
	art := &Article{Title: "Getting a Wes Anderson Look", Lines: strings.Split(text, "\n")}

	recipes, skipped := recipesFrom(art, "", "Vibrant Arizona", "u", "listing", "X-Trans V")
	if len(recipes) != 2 || recipes[0].Name != "Vibrant Arizona" || recipes[1].Name != "Indoor Angouleme" {
		t.Fatalf("recipes = %v", names(recipes))
	}
	if recipes[0].ColorChromeFXBlue[0] != "Weak" {
		t.Errorf("kept the wrong version: FX Blue %v", recipes[0].ColorChromeFXBlue)
	}
	if len(skipped) != 1 || skipped[0] != "Vibrant Arizona (X-Trans IV)" {
		t.Errorf("skipped = %v", skipped)
	}

	// Without a sensor, every version is kept; same names get numbers.
	recipes, skipped = recipesFrom(art, "", "Vibrant Arizona", "u", "listing", "")
	if got := names(recipes); len(got) != 3 || got[0] != "Vibrant Arizona #1" || got[1] != "Vibrant Arizona #2" || len(skipped) != 0 {
		t.Errorf("recipes = %v, skipped = %v", got, skipped)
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
	r := &recipe.Recipe{DRangePriority: []string{"Strong"}}
	for _, m := range missing(r) {
		if m == "highlight" || m == "shadow" {
			t.Errorf("missing = %v", missing(r))
		}
	}
}
