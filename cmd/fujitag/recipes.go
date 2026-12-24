package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/rbscholtus/fujitag/internal/match"
	"github.com/rbscholtus/fujitag/internal/recipe"
)

const recipesHelp = `Usage: fujitag recipes [flags]

Writes all recipes in your recipe list, one per variant: as CSV (one column
per setting, to compare them in a spreadsheet), as text ("Label: value"
lines), or for pratik's Film Recipes app (a snippet to paste into the
browser console on its page). Reads recipes.json and makes no requests;
"fujitag scrape -offline" rebuilds it from saved pages.

Examples:
  fujitag recipes -out recipes.csv
  fujitag recipes -format text -out recipes.txt
  fujitag recipes -format pratik -out film-recipes.js
                                then paste the file into the browser console
                                on https://pratik2358.github.io/fuji-recipes/
  fujitag recipes -format text -sensor "X-Trans V"
`

// Recipe export formats.
const (
	formatCSV    = "csv"
	formatText   = "text"
	formatPratik = "pratik"
)

// pratikSensors are exported to pratik's app by default: it writes to recent
// cameras, and X-Trans IV recipes are commonly used on X-Trans V.
var pratikSensors = []string{"X-Trans V", "X-Trans IV"}

func cmdRecipes(args []string, stdout io.Writer) error {
	dir, err := dataDir()
	if err != nil {
		return err
	}
	fs := flag.NewFlagSet("recipes", flag.ContinueOnError)
	out := fs.String("out", "-", "`file` to write (- for standard output)")
	format := fs.String("format", formatCSV, "`format`: csv, text or pratik (for pratik's Film Recipes app)")
	sensorFlag := fs.String("sensor", "", "only variants for these `sensors`, separated by commas, e.g. \"X-Trans V,X-Trans IV\" (default: all; for -format pratik X-Trans V and IV)")
	recipesPath := fs.String("recipes", filepath.Join(dir, recipesFile), "recipes `file`, made by fujitag scrape")
	if help, err := parseFlags(fs, args, recipesHelp, []string{"out", "format", "sensor"}, stdout); help || err != nil {
		return err
	}
	if *format != formatCSV && *format != formatText && *format != formatPratik {
		return fmt.Errorf("recipes: -format must be csv, text or pratik, not %q", *format)
	}
	sensors, err := parseSensors(*sensorFlag)
	if err != nil {
		return err
	}
	if *sensorFlag == "" && *format == formatPratik {
		sensors = pratikSensors
	}
	recipes, err := loadRecipes(*recipesPath)
	if err != nil {
		return err
	}
	exports := recipe.Exports(recipes, sensors)
	switch *format {
	case formatText:
		return writeOut("recipes", *out, stdout, func(w io.Writer) error { return writeRecipesText(w, exports) })
	case formatPratik:
		return writeOut("recipes", *out, stdout, func(w io.Writer) error { return writePratik(w, exports) })
	}
	records := make([][]string, len(exports))
	for i, e := range exports {
		records[i] = recipe.TableRow(e.Recipe.Name, e.Variant)
	}
	return writeCSV(*out, stdout, recipe.TableHeader(), records)
}

// parseSensors reads -sensor: names from recipe.Sensors, case ignored.
func parseSensors(s string) ([]string, error) {
	var out []string
	for part := range strings.SplitSeq(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		found := false
		for _, known := range recipe.Sensors {
			if strings.EqualFold(known, part) || strings.EqualFold(strings.ReplaceAll(known, " ", ""), strings.ReplaceAll(part, " ", "")) {
				out, found = append(out, known), true
			}
		}
		if !found {
			return nil, fmt.Errorf("recipes: unknown -sensor %q (%s)", part, strings.Join(recipe.Sensors, ", "))
		}
	}
	return out, nil
}

// writeRecipesText writes each variant as a block of "Label: value" lines,
// as published (alternatives in brackets), with a blank line between blocks.
// One block is what pratik's "Paste recipe" reads, and fujitag's own parser
// reads it too.
func writeRecipesText(w io.Writer, exports []recipe.Export) error {
	var b strings.Builder
	for i, e := range exports {
		if i > 0 {
			b.WriteString("\n")
		}
		v := e.Variant
		lines := []string{"Name: " + e.Name}
		if len(v.Sensors) > 0 {
			lines = append(lines, "Sensors: "+strings.Join(v.Sensors, ", "))
		}
		lines = append(lines, match.SettingsLines(&v.Settings, true)...)
		if v.ISO != "" {
			lines = append(lines, "ISO: "+v.ISO)
		}
		if v.Exposure != "" {
			lines = append(lines, "Exposure Compensation: "+v.Exposure)
		}
		if v.URL != "" {
			lines = append(lines, "URL: "+v.URL)
		}
		b.WriteString(strings.Join(lines, "\n") + "\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// writePratik writes a JavaScript snippet for the browser console on pratik's
// Film Recipes page. It adds the recipes to the app's "My recipes"
// (localStorage fr.mine), replacing those of an earlier fujitag import and
// keeping the user's own, then reloads the page. See docs/decisions.md D21.
func writePratik(w io.Writer, exports []recipe.Export) error {
	var items []string
	var errs []error
	ids := map[string]int{}
	for _, e := range exports {
		p, err := e.Pratik()
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if ids[p.ID]++; ids[p.ID] > 1 {
			p.ID = fmt.Sprintf("%s-%d", p.ID, ids[p.ID])
		}
		js, err := json.Marshal(p)
		if err != nil {
			return fmt.Errorf("recipes: %w", err)
		}
		items = append(items, "    "+string(js))
	}
	if len(items) == 0 {
		return errors.Join(append(errs, errors.New("recipes: nothing to export"))...)
	}
	_, err := fmt.Fprintf(w, `// fujitag: %d recipes for Film Recipes (https://pratik2358.github.io/fuji-recipes/).
// Paste this into the browser console on that page and press Enter. It adds
// the recipes to "My recipes", replaces those of an earlier fujitag import and
// keeps your own, then reloads the page. For your own browser only: don't
// publish it.
(() => {
  if (!document.querySelector('#btn-paste')) throw new Error('Open Film Recipes first, then paste this into its console.');
  const add = [
%s
  ];
  const key = 'fr.mine';
  const mine = JSON.parse(localStorage.getItem(key) || '[]').filter(r => !String(r.id).startsWith(%q));
  localStorage.setItem(key, JSON.stringify([...mine, ...add]));
  console.log('fujitag: added ' + add.length + ' recipes, kept ' + mine.length + ' of your own');
  location.reload();
})();
`, len(items), strings.Join(items, ",\n"), recipe.PratikIDPrefix)
	if err != nil {
		return err
	}
	return errors.Join(errs...)
}
