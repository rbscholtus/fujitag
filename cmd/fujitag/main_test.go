package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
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
	for _, cmd := range []string{"scrape", "parse", "recipes", "describe", "tag", "version"} {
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
		"DSCF0001.JPG + .RAF,X-T5,Classic Chrome,exact,Kodak Gold 200,X-Trans V,0,DSCF0001 - Kodak Gold 200 (Classic Chrome),Recipe: Kodak Gold 200 (Classic Chrome) / Settings: DR400 · ",
		"DSCF0002.JPG,X-T5,Velvia,none,,,,DSCF0002 - Velvia,Film Sim: Velvia / Settings: ",
	} {
		if !strings.Contains(csv, want) {
			t.Errorf("CSV lacks %q:\n%s", want, csv)
		}
	}
	if strings.Contains(csv, "DSCF0001.RAF:") {
		t.Error("a RAF file must never be written")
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
	dir := t.TempDir()
	base := filepath.Join(dir, "DSCF0001")
	for _, f := range []string{".JPG", ".RAF"} {
		if err := os.WriteFile(base+f, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	gold := func(path string) map[string]any {
		return map[string]any{
			"SourceFile": path, "IFD0:Model": "X-T5",
			"FujiFilm:FilmMode": 1536.0, "FujiFilm:Saturation": 192.0,
			"FujiFilm:HighlightTone": 24.0, "FujiFilm:ShadowTone": -8.0,
			"FujiFilm:Sharpness": 2.0, "FujiFilm:NoiseReduction": 736.0, "FujiFilm:Clarity": -2000.0,
			"FujiFilm:GrainEffectRoughness": 64.0, "FujiFilm:GrainEffectSize": 16.0,
			"FujiFilm:ColorChromeEffect": 32.0, "FujiFilm:ColorChromeFXBlue": 0.0,
			"FujiFilm:WhiteBalance": 256.0, "FujiFilm:WhiteBalanceFineTune": "80 -100",
			"FujiFilm:DynamicRangeSetting": 1.0, "FujiFilm:DevelopmentDynamicRange": 400.0,
		}
	}
	jpg := gold(base + ".JPG")
	jpg["XMP-dc:Description"] = "My caption"
	raf := gold(base + ".RAF")
	oldScript := map[string]any{"SourceFile": base + ".xmp", "XMP-dc:Title": "Classic Chrome", "XMP-xmp:Rating": 3.0}
	ownSidecar := map[string]any{"SourceFile": base + ".JPG.xmp", "XMP-fujitag:Recipe": "Old", "XMP-dc:Description": "Recipe: Old (Velvia)"}
	m := &match.Matcher{Recipes: recipes, Config: match.Default}
	opt := tag.Options{Fields: []string{tag.FieldTitle, tag.FieldDescription, tag.FieldKeywords}, Fujitag: true, Cleanup: true}

	var warnings bytes.Buffer
	run := func(mode string, objs ...map[string]any) map[string]tag.Target {
		t.Helper()
		warnings.Reset()
		rows, ts, counts := plan(m, objs, opt, mode, &warnings)
		if counts[match.Exact] != 1 || len(rows) != 1 {
			t.Fatalf("%s: counts %v, rows %d", mode, counts, len(rows))
		}
		out := map[string]tag.Target{}
		for _, tg := range ts {
			if err := tag.Safe(tg); err != nil {
				t.Errorf("%s: %v", mode, err)
			}
			out[filepath.Base(tg.Path)] = tg
		}
		return out
	}
	value := func(tg tag.Target, name string) string {
		for _, c := range tg.Changes {
			if c.Tag == name && len(c.Values) > 0 {
				return c.Values[0]
			}
		}
		return ""
	}

	// both: in the JPG, and in the RAF's sidecar. The shared DSCF0001.xmp of
	// earlier versions (with the old script's title and a rating) becomes
	// DSCF0001.RAF.xmp; the old DSCF0001.JPG.xmp holds only fujitag's data, so
	// it's deleted.
	got := run(writeBoth, jpg, raf, oldScript, ownSidecar)
	if _, ok := got["DSCF0001.RAF"]; ok {
		t.Error("RAF written")
	}
	if d := value(got["DSCF0001.JPG"], "XMP-dc:Description"); !strings.HasPrefix(d, "My caption\nRecipe: Kodak Gold 200 (Classic Chrome)\nSettings: DR400 · ") {
		t.Errorf("JPG description %q", d)
	}
	if tg := got["DSCF0001.xmp"]; tg.Rename != "DSCF0001.RAF.xmp" || value(tg, "XMP-dc:Title") != "DSCF0001 - Kodak Gold 200 (Classic Chrome)" {
		t.Errorf("shared sidecar not moved to the RAF's: %+v", tg)
	}
	if !got["DSCF0001.JPG.xmp"].Delete {
		t.Errorf("empty DSCF0001.JPG.xmp not deleted: %+v", got["DSCF0001.JPG.xmp"])
	}

	// When DSCF0001.RAF.xmp exists, it's written, and the shared sidecar is
	// only cleaned: the rating keeps it, so there's a warning.
	rafSidecar := map[string]any{"SourceFile": base + ".RAF.xmp", "XMP-xmp:Rating": 5.0}
	got = run(writeBoth, jpg, raf, oldScript, rafSidecar)
	if value(got["DSCF0001.RAF.xmp"], "XMP-fujitag:Recipe") == "" {
		t.Errorf("RAF sidecar: %+v", got["DSCF0001.RAF.xmp"])
	}
	if tg := got["DSCF0001.xmp"]; tg.Rename != "" || tg.Delete || value(tg, "XMP-dc:Title") != "" {
		t.Errorf("shared sidecar next to DSCF0001.RAF.xmp: %+v", tg)
	}
	if !strings.Contains(warnings.String(), "DSCF0001.xmp: not moved") {
		t.Errorf("no warning: %q", warnings.String())
	}

	// jpeg: only the JPG; the shared sidecar loses the old title but keeps the
	// rating, so it moves. Without the rating it would be empty: deleted.
	got = run(writeJPEG, jpg, raf, oldScript)
	if tg, ok := got["DSCF0001.xmp"]; !ok || tg.Delete || tg.Rename != "DSCF0001.RAF.xmp" || value(tg, "XMP-dc:Title") != "" || value(tg, "XMP-fujitag:Recipe") != "" {
		t.Errorf("shared sidecar in jpeg mode: %+v", tg)
	}
	titleOnly := map[string]any{"SourceFile": base + ".xmp", "XMP-dc:Title": "Classic Chrome", "XMP-x:XMPToolkit": "Image::ExifTool 12.76"}
	if got = run(writeJPEG, jpg, raf, titleOnly); !got["DSCF0001.xmp"].Delete {
		t.Errorf("empty shared sidecar not deleted: %+v", got["DSCF0001.xmp"])
	}

	// sidecar: only DSCF0001.RAF.xmp, nothing in the JPG itself.
	got = run(writeSidecar, jpg, raf)
	if _, ok := got["DSCF0001.JPG"]; ok {
		t.Error("JPG written in sidecar mode")
	}
	if value(got["DSCF0001.RAF.xmp"], "XMP-fujitag:Recipe") == "" || len(got) != 1 {
		t.Errorf("sidecars: %v", got)
	}

	// A JPG without a RAF gets DSCF0002.JPG.xmp, only in sidecar mode.
	if err := os.WriteFile(filepath.Join(dir, "DSCF0002.JPG"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	solo := gold(filepath.Join(dir, "DSCF0002.JPG"))
	if got := run(writeSidecar, solo); value(got["DSCF0002.JPG.xmp"], "XMP-fujitag:Recipe") == "" {
		t.Errorf("JPG-only sidecar mode: %v", got)
	}
	rows, ts, _ := plan(m, []map[string]any{solo}, opt, writeBoth, io.Discard)
	for _, tg := range ts {
		if strings.HasSuffix(tg.Path, ".xmp") {
			t.Errorf("sidecar %s created without a RAF", tg.Path)
		}
	}
	if rows[0].title != "DSCF0002 - Kodak Gold 200 (Classic Chrome)" {
		t.Errorf("title %q", rows[0].title)
	}

	// A RAF on its own is matched from the RAF and gets its sidecar.
	if err := os.WriteFile(filepath.Join(dir, "DSCF0003.RAF"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	rafOnly := gold(filepath.Join(dir, "DSCF0003.RAF"))
	if got := run(writeBoth, rafOnly); value(got["DSCF0003.RAF.xmp"], "XMP-fujitag:Recipe") != "Kodak Gold 200" {
		t.Errorf("RAF-only: %v", got)
	}
}

func TestReport(t *testing.T) {
	var out, errOut bytes.Buffer
	failed := report([]tag.Result{
		{Target: tag.Target{Path: "a/DSCF0001.JPG"}, Action: tag.Updated},
		{Target: tag.Target{Path: "a/DSCF0001.RAF.xmp"}, Action: tag.Created},
		{Target: tag.Target{Path: "a/DSCF0002.xmp", Rename: "DSCF0002.RAF.xmp"}, Action: tag.Renamed},
		{Target: tag.Target{Path: "a/DSCF0003.JPG"}, Action: tag.Failed, Err: errors.New("disk full")},
	}, "3 exact", 1, &out, &errOut)
	want := `updated a/DSCF0001.JPG
created a/DSCF0001.RAF.xmp
renamed a/DSCF0002.xmp → DSCF0002.RAF.xmp
3 exact; files: 1 updated, 1 created, 1 renamed, 1 failed, 1 locked, skipped
`
	if out.String() != want || failed != 1 {
		t.Errorf("failed %d, output:\n%s", failed, out.String())
	}
	if errOut.String() != "failed  a/DSCF0003.JPG: disk full\n" {
		t.Errorf("errors %q", errOut.String())
	}
	out.Reset()
	report(nil, "3 exact", 0, &out, &errOut)
	if out.String() != "3 exact; files: nothing to change\n" {
		t.Errorf("no changes: %q", out.String())
	}
}
