package main

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/rbscholtus/fujitag/internal/match"
	"github.com/rbscholtus/fujitag/internal/tag"
)

func TestRunVersionAndUsage(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run(context.Background(), []string{"version"}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), "fujitag ") {
		t.Errorf("version output = %q", out.String())
	}
	if err := run(context.Background(), []string{"nope"}, &out, &errOut); err == nil {
		t.Error("want an error for an unknown command")
	}
	if !strings.Contains(errOut.String(), "Usage:") {
		t.Error("unknown command should print the usage")
	}
}

func TestRunParse(t *testing.T) {
	var out, errOut bytes.Buffer
	err := run(context.Background(), []string{"parse", "../../internal/scrape/testdata/kodak-gold-200.html"}, &out, &errOut)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"name": "Kodak Gold 200"`, `"film_simulation": [`, `"Classic Chrome"`, `"wb_shift_blue": [`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("parse output lacks %s:\n%s", want, out.String())
		}
	}
}

// The usage text must mention every command that run() accepts.
func TestUsageListsCommands(t *testing.T) {
	for _, cmd := range []string{"scrape", "parse", "version"} {
		if !strings.Contains(usage, "fujitag "+cmd) {
			t.Errorf("usage doesn't mention %q", cmd)
		}
	}
}

func TestRunMatchDryRun(t *testing.T) {
	var out, errOut bytes.Buffer
	err := run(context.Background(), []string{"tag", "-dry-run",
		"-recipes", "testdata/recipes.json", "-from-json", "testdata/photos.json"}, &out, &errOut)
	if err != nil {
		t.Fatal(err)
	}
	csv := out.String()
	for _, want := range []string{
		"DSCF0001.JPG,X-T5,Classic Chrome,exact,Kodak Gold 200,X-Trans V,0,Recipe: Kodak Gold 200 (Classic Chrome)",
		"DSCF0002.JPG,X-T5,Velvia,none,,,,Film Sim: Velvia",
	} {
		if !strings.Contains(csv, want) {
			t.Errorf("CSV lacks %q:\n%s", want, csv)
		}
	}
	if strings.Contains(csv, ".RAF") {
		t.Error("RAF files must not be listed")
	}
	if err := run(context.Background(), []string{"tag", "-recipes", "testdata/recipes.json", "-from-json", "testdata/photos.json"}, &out, &errOut); err == nil {
		t.Error("want an error for -from-json without -dry-run")
	}
}

func TestPlanTargets(t *testing.T) {
	recipes, err := loadRecipes("testdata/recipes.json")
	if err != nil {
		t.Fatal(err)
	}
	gold := map[string]any{
		"SourceFile": "DSCF0001.JPG", "IFD0:Model": "X-T5",
		"FujiFilm:FilmMode": 1536.0, "FujiFilm:Saturation": 192.0,
		"FujiFilm:HighlightTone": 24.0, "FujiFilm:ShadowTone": -8.0,
		"FujiFilm:Sharpness": 2.0, "FujiFilm:NoiseReduction": 736.0, "FujiFilm:Clarity": -2000.0,
		"FujiFilm:GrainEffectRoughness": 64.0, "FujiFilm:GrainEffectSize": 16.0,
		"FujiFilm:ColorChromeEffect": 32.0, "FujiFilm:ColorChromeFXBlue": 0.0,
		"FujiFilm:WhiteBalance": 256.0, "FujiFilm:WhiteBalanceFineTune": "80 -100",
		"FujiFilm:DynamicRangeSetting": 1.0, "FujiFilm:DevelopmentDynamicRange": 400.0,
		"XMP-dc:Description": "My caption",
	}
	ownSidecar := map[string]any{"SourceFile": "DSCF0001.JPG.xmp", "XMP-fujitag:Recipe": "Old", "XMP-dc:Description": "Recipe: Old (Velvia)"}
	rawSidecar := map[string]any{"SourceFile": "DSCF0001.xmp", "XMP-dc:Title": "Classic Chrome", "XMP-xmp:Rating": 3.0}
	objs := []map[string]any{gold, ownSidecar, rawSidecar}
	m := &match.Matcher{Recipes: recipes, Config: match.Default}
	opt := tag.Options{Fields: []string{tag.FieldDescription}, Fujitag: true, Cleanup: true}

	byPath := func(ts []tag.Target) map[string]tag.Target {
		out := map[string]tag.Target{}
		for _, tg := range ts {
			out[tg.Path] = tg
		}
		return out
	}

	_, ts, counts := plan(m, objs, opt, false, false, io.Discard)
	got := byPath(ts)
	if counts[match.Exact] != 1 || len(got) != 3 {
		t.Fatalf("counts %v, targets %v", counts, got)
	}
	for _, tg := range ts {
		if err := tag.Safe(tg); err != nil {
			t.Error(err)
		}
	}
	if c := got["DSCF0001.JPG"].Changes[0]; c.Values[0] != "My caption\nRecipe: Kodak Gold 200 (Classic Chrome)" {
		t.Errorf("photo description %q", c.Values)
	}

	// Sidecar mode: the photo has only its old line removed; the recipe goes to DSCF0001.JPG.xmp.
	_, ts, _ = plan(m, objs, opt, true, false, io.Discard)
	got = byPath(ts)
	if _, ok := got["DSCF0001.JPG.xmp"]; !ok {
		t.Errorf("no own sidecar target: %v", got)
	}
	for _, tg := range ts {
		if err := tag.Safe(tg); err != nil {
			t.Error(err)
		}
	}

	// No cleanup: the RAF sidecar is left alone.
	opt.Cleanup = false
	_, ts, _ = plan(m, objs, opt, false, false, io.Discard)
	if _, ok := byPath(ts)["DSCF0001.xmp"]; ok {
		t.Error("RAF sidecar touched without cleanup")
	}
}
