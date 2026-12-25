package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rbscholtus/fujitag/internal/recipe"
	"github.com/rbscholtus/fujitag/internal/scrape"
)

const (
	testListing = "https://fujixweekly.com/fujifilm-x-trans-v-recipes/"
	testArticle = "https://fujixweekly.com/2023/10/24/kodak-gold-200/"
	testOther   = "https://fujixweekly.com/2024/01/02/soft-light/"
)

// scrapedHome makes a home folder with two saved articles and scrapes them.
func scrapedHome(t *testing.T) (dir, out string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir = filepath.Join(home, ".fujitag")
	cache := filepath.Join(dir, "cache")
	if err := os.MkdirAll(cache, 0o750); err != nil {
		t.Fatal(err)
	}
	article := func(name string) string {
		return `<h1 class="entry-title">` + name + `</h1><div class="entry-content"><p>Film Simulation: Classic Chrome<br>Dynamic Range: DR400<br>` +
			`Highlight: -1<br>Shadow: +1<br>Color: +2<br>Sharpness: -2<br>Clarity: -2</p></div>`
	}
	for url, body := range map[string]string{
		testListing: `<a href="` + testArticle + `">Kodak Gold 200</a> <a href="` + testOther + `">Soft Light</a>`,
		testArticle: article("Kodak Gold 200"),
		testOther:   article("Soft Light"),
	} {
		if err := os.WriteFile(scrape.CachePath(cache, url), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir, rescrape(t)
}

func rescrape(t *testing.T, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := run(context.Background(), append([]string{"scrape", "-offline", "-listing", testListing}, args...), &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func describe(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := cmdDescribe(args, strings.NewReader(stdin), &out)
	return out.String(), err
}

func detailJSON(t *testing.T, list ...scrape.Detail) string {
	t.Helper()
	b, err := json.Marshal(list)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestDescribe(t *testing.T) {
	dir, scraped := scrapedHome(t)
	if !strings.Contains(scraped, "2 recipes have no author, description or tags yet") || !strings.Contains(scraped, " describe ") {
		t.Errorf("scrape doesn't suggest describing:\n%s", scraped)
	}
	out, err := describe(t, "", "-limit", "1")
	if err != nil || !strings.Contains(out, "1 of the 2 recipes left") || !strings.Contains(out, testArticle) || strings.Contains(out, testOther) ||
		!strings.Contains(out, "describe -limit 1 -import FILE") {
		t.Errorf("batch: %v\n%s", err, out)
	}
	for _, tag := range recipe.Tags {
		if !strings.Contains(out, "   - "+tag.Name+": "+tag.Meaning+"\n") {
			t.Errorf("instructions lack tag %q", tag.Name)
		}
	}

	// A wrong answer changes nothing.
	path := filepath.Join(dir, recipesFile)
	before, _ := os.ReadFile(path)
	gold := scrape.Detail{URL: testArticle, Name: "Kodak Gold 200", Author: "Ann", Description: `Warm "golden" light </script>`, Tags: []string{"Daylight", "warm"}}
	if _, err := describe(t, detailJSON(t, gold, scrape.Detail{URL: "x"}), "-import", "-"); err == nil {
		t.Error("want an error for an unknown recipe")
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(before, after) {
		t.Error("recipes.json changed by a failed import")
	}

	answers := filepath.Join(t.TempDir(), "answers.json")
	if err := os.WriteFile(answers, []byte(detailJSON(t, gold)), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := describe(t, "", "-import", answers); err != nil || !strings.Contains(out, "saved 1; 1 recipes left") {
		t.Errorf("import: %v, %s", err, out)
	}

	// Scraping again keeps it, also when the recipe itself is left out.
	rescrape(t, "-limit", "1")
	if err := os.WriteFile(filepath.Join(dir, "skip-urls.txt"), []byte(testArticle+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	rescrape(t)
	if err := os.WriteFile(filepath.Join(dir, "skip-urls.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if out := rescrape(t); !strings.Contains(out, "\n1 recipes have no author") {
		t.Errorf("details lost by scraping:\n%s", out)
	}

	// The pratik export has them, and says one is missing.
	var js, errOut bytes.Buffer
	if err := run(context.Background(), []string{"recipes", "-format", "pratik"}, &js, &errOut); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(js.String(), `"by":"Ann"`) || !strings.Contains(js.String(), `Warm \"golden\" light \u003c/script\u003e`) ||
		!strings.Contains(js.String(), `"tags":["color","daylight","warm","fujitag"]`) {
		t.Errorf("export lacks the details:\n%s", js.String())
	}
	if !strings.Contains(errOut.String(), "1 of these 2 recipes") {
		t.Errorf("no hint: %q", errOut.String())
	}

	// All described: nothing left, and scrape no longer asks.
	soft := scrape.Detail{URL: testOther, Name: "Soft Light", Author: "Bo", Description: "Soft.", Tags: []string{"soft"}}
	if _, err := describe(t, detailJSON(t, soft), "-import", "-"); err != nil {
		t.Fatal(err)
	}
	if out, err := describe(t, ""); err != nil || !strings.Contains(out, "nothing left to do") {
		t.Errorf("done: %v, %s", err, out)
	}
	if out := rescrape(t); strings.Contains(out, "no author") {
		t.Errorf("scrape still asks:\n%s", out)
	}
}

func TestDescribeWithoutSavedPages(t *testing.T) {
	dir, _ := scrapedHome(t)
	if err := os.RemoveAll(filepath.Join(dir, "cache")); err != nil {
		t.Fatal(err)
	}
	if out, err := describe(t, ""); err != nil || !strings.Contains(out, "2 recipes can't be described") || strings.Contains(out, "PAGE") {
		t.Errorf("%v\n%s", err, out)
	}
}

// A recipe list that can't be read isn't replaced: its details would be lost.
func TestScrapeKeepsUnreadableRecipeList(t *testing.T) {
	dir, _ := scrapedHome(t)
	path := filepath.Join(dir, recipesFile)
	if err := os.WriteFile(path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), []string{"scrape", "-offline", "-listing", testListing}, io.Discard, io.Discard); err == nil {
		t.Error("want an error")
	}
	if data, _ := os.ReadFile(path); string(data) != "{broken" {
		t.Errorf("replaced by %q", data)
	}
}

func TestShellQuote(t *testing.T) {
	for in, want := range map[string]string{"/a/b-c.json": "/a/b-c.json", "/a b/it's": `'/a b/it'\''s'`, "": "''"} {
		if got := shellQuote(in); got != want {
			t.Errorf("%q: %s, want %s", in, got, want)
		}
	}
}
