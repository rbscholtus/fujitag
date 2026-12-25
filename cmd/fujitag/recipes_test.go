package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestRunRecipes(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run(context.Background(), []string{"recipes", "-recipes", "testdata/recipes.json"}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(&out).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 { // header and the one variant in the testdata
		t.Fatalf("got %d records, want 2:\n%v", len(records), records)
	}
	header, row := records[0], records[1]
	for col, want := range map[string]string{"Recipe": "Kodak Gold 200", "Film Simulation": "Classic Chrome", "Highlight": "-1.5", "WB Blue": "-5"} {
		i := slices.Index(header, col)
		if i < 0 {
			t.Errorf("no column %q in %v", col, header)
			continue
		}
		if row[i] != want {
			t.Errorf("%s = %q, want %q", col, row[i], want)
		}
	}
}

func TestRunRecipesText(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run(context.Background(), []string{"recipes", "-format", "text", "-recipes", "testdata/recipes.json"}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	for _, want := range []string{"Name: Kodak Gold 200\nSensors: X-Trans V\nFilm Simulation: Classic Chrome\nDynamic Range: DR400\n",
		"White Balance: Daylight, +4 Red & -5 Blue\nHighlight: -1.5\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("text lacks %q:\n%s", want, text)
		}
	}
	// Only X-Trans IV: the X-Trans V recipe is left out.
	out.Reset()
	if err := run(context.Background(), []string{"recipes", "-format", "text", "-sensor", "x-trans iv", "-recipes", "testdata/recipes.json"}, &out, &errOut); err != nil || out.Len() != 0 {
		t.Errorf("-sensor: err %v, output %q", err, out.String())
	}
	if err := run(context.Background(), []string{"recipes", "-sensor", "X-Trans 9", "-recipes", "testdata/recipes.json"}, &out, &errOut); err == nil {
		t.Error("want an error for an unknown sensor")
	}
	if err := run(context.Background(), []string{"recipes", "-format", "xml", "-recipes", "testdata/recipes.json"}, &out, &errOut); err == nil {
		t.Error("want an error for an unknown format")
	}
}

func TestRunRecipesPratik(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run(context.Background(), []string{"recipes", "-format", "pratik", "-recipes", "testdata/recipes.json"}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	js := out.String()
	start, end := strings.Index(js, "const add = ["), strings.Index(js, "\n  ];\n")
	if start < 0 || end < start {
		t.Fatalf("no recipe array in:\n%s", js)
	}
	var add []map[string]any
	if err := json.Unmarshal([]byte(js[start+len("const add = "):end+len("\n  ]")]), &add); err != nil {
		t.Fatalf("recipe array isn't JSON: %v", err)
	}
	if len(add) != 1 || add[0]["id"] != "fujitag-kodak-gold-200" || add[0]["film"] != "classic-chrome" || add[0]["wbBlue"] != -5.0 {
		t.Errorf("recipes: %v", add)
	}
	for _, want := range []string{"localStorage.getItem('fr.mine')", `startsWith("fujitag-")`, "localStorage.setItem('fujitag.backup', before)", "location.reload()"} {
		if !strings.Contains(js, want) {
			t.Errorf("snippet lacks %q", want)
		}
	}
}
