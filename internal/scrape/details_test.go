package scrape

import (
	"slices"
	"strings"
	"testing"

	"github.com/rbscholtus/fujitag/internal/recipe"
)

func detailsFile() *File {
	v := func(url, sensor string) *recipe.Variant {
		return &recipe.Variant{URL: url, Sensors: []string{sensor}}
	}
	return &File{Recipes: []*recipe.Recipe{
		{Name: "Gold", Variants: []*recipe.Variant{v("u/two", "X-Trans V"), v("u/two", "X-Trans IV"), v("u/old", "X-Trans III")}},
		{Name: "Noir", Variants: []*recipe.Variant{v("u/two", "X-Trans V")}},
		{Name: "No article", Variants: []*recipe.Variant{{}}},
	}}
}

func TestDetailsApplyAndUndescribed(t *testing.T) {
	f := detailsFile()
	f.ApplyDetails()
	if got := f.Undescribed(); len(got) != 3 { // Gold in two articles, Noir
		t.Fatalf("undescribed: %+v", got)
	}
	if err := f.AddDetails([]Detail{{URL: "u/two", Name: "gold ", Author: " Ann ", Description: "Warm.", Tags: []string{"warm"}}}); err != nil {
		t.Fatal(err)
	}
	gold := f.Recipes[0].Variants
	if gold[0].Author != "Ann" || gold[1].Description != "Warm." || gold[2].Description != "" || f.Recipes[1].Variants[0].Description != "" {
		t.Errorf("applied to the wrong variants: %+v", gold)
	}
	if f.Details[0].Name != "Gold" || len(f.Undescribed()) != 2 {
		t.Errorf("details %+v, undescribed %+v", f.Details, f.Undescribed())
	}
	// Importing again replaces.
	if err := f.AddDetails([]Detail{{URL: "u/two", Name: "Gold", Author: "Bo", Description: "Cool.", Tags: []string{"warm"}}}); err != nil || len(f.Details) != 1 || gold[0].Author != "Bo" {
		t.Errorf("replace: %v, %+v", err, f.Details)
	}
}

func TestDetailsRenamedRecipe(t *testing.T) {
	f := detailsFile()
	f.Details = []Detail{
		{URL: "u/old", Name: "Glod", Author: "Ann", Description: "Old.", Tags: []string{"warm"}},
		{URL: "u/two", Name: "Other", Author: "Ann", Description: "Not known whose.", Tags: []string{"warm"}},
	}
	f.ApplyDetails()
	if got := f.Recipes[0].Variants; got[2].Description != "Old." || got[0].Description != "" {
		t.Errorf("renamed: %+v", got)
	}
	if err := f.AddDetails([]Detail{{URL: "u/old", Name: "Gold", Author: "Ann", Description: "New.", Tags: []string{"warm"}}}); err != nil {
		t.Fatal(err)
	}
	if len(f.Details) != 2 || slices.ContainsFunc(f.Details, func(d Detail) bool { return d.Name == "Glod" }) {
		t.Errorf("entry under the old name kept: %+v", f.Details)
	}
}

func TestAddDetailsChecksEverythingFirst(t *testing.T) {
	good := Detail{URL: "u/two", Name: "Noir", Author: "Ann", Description: "Dark.", Tags: []string{"warm"}}
	with := func(change func(*Detail)) Detail { d := good; change(&d); return d }
	for want, d := range map[string]Detail{
		"no recipe has this url":      with(func(d *Detail) { d.Name = "Gone" }),
		"twice":                       good,
		"author is empty":             with(func(d *Detail) { d.Name, d.Author = "Gold", " " }),
		"description has 301":         with(func(d *Detail) { d.Name, d.Description = "Gold", strings.Repeat("é", 301) }),
		"description has a line brea": with(func(d *Detail) { d.Name, d.Description = "Gold", "a\nb" }),
	} {
		f := detailsFile()
		err := f.AddDetails([]Detail{good, d})
		if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "entry 2") {
			t.Errorf("want an error with %q, got %v", want, err)
		}
		if len(f.Details) != 0 {
			t.Errorf("%s: saved in part", want)
		}
	}
	f := detailsFile()
	if err := f.AddDetails([]Detail{{}, {URL: "x"}}); err == nil || !strings.Contains(err.Error(), "entry 1") || !strings.Contains(err.Error(), "entry 2") {
		t.Errorf("want every problem, got %v", err)
	}
}

func TestReadDetails(t *testing.T) {
	for _, bad := range []string{``, `[]`, `{}`, `[{"url":"u","maker":"x"}]`, `[{"url":"u"}] more`} {
		if _, err := ReadDetails(strings.NewReader(bad)); err == nil {
			t.Errorf("%q: want an error", bad)
		}
	}
	if l, err := ReadDetails(strings.NewReader(`[{"url":"u","name":"n","author":"a","description":"d"}]` + "\n")); err != nil || len(l) != 1 {
		t.Errorf("%v, %v", l, err)
	}
}

func TestDetailsTags(t *testing.T) {
	f := detailsFile()
	f.ApplyDetails()
	add := func(tags ...string) error {
		return f.AddDetails([]Detail{{URL: "u/two", Name: "Gold", Author: "Ann", Description: "Warm.", Tags: tags}})
	}
	for _, tags := range [][]string{nil, {"sunny"}, {"warm", "warm"}, {"warm", "cool", "soft", "vivid", "night"}} {
		if err := add(tags...); err == nil {
			t.Errorf("tags %q: want an error", tags)
		}
	}
	if err := add(" Night ", "WARM"); err != nil {
		t.Fatal(err)
	}
	if v := f.Recipes[0].Variants[0]; !slices.Equal(v.Tags, []string{"night", "warm"}) {
		t.Errorf("tags %q, want folded and in order", v.Tags)
	}
	if err := add("sunny", "warm"); err == nil || !strings.Contains(err.Error(), `"sunny" not in the tag list (daylight, overcast`) {
		t.Errorf("unknown tag error: %v", err)
	}
}

// A recipe described before tags existed is listed again, with its author
// and description, and an answer with only tags keeps them.
func TestDetailsTagsOnly(t *testing.T) {
	f := detailsFile()
	f.Details = []Detail{{URL: "u/two", Name: "Gold", Author: "Ann", Description: "Warm."}}
	f.ApplyDetails()
	var listed *Detail
	for _, d := range f.Undescribed() {
		if d.URL == "u/two" && d.Name == "Gold" {
			listed = &d
		}
	}
	if listed == nil || listed.Author != "Ann" || listed.Description != "Warm." {
		t.Fatalf("untagged recipe not listed with its details: %+v", f.Undescribed())
	}
	if err := f.AddDetails([]Detail{{URL: "u/two", Name: "Gold", Tags: []string{"sunset"}}}); err != nil {
		t.Fatal(err)
	}
	if v := f.Recipes[0].Variants[0]; v.Author != "Ann" || v.Description != "Warm." || v.Tags[0] != "sunset" {
		t.Errorf("tags only: %+v", v)
	}
	// Without an earlier description, tags alone aren't enough.
	if err := f.AddDetails([]Detail{{URL: "u/two", Name: "Noir", Tags: []string{"night"}}}); err == nil {
		t.Error("want an error for tags only on an undescribed recipe")
	}
}
