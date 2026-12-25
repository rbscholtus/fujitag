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

func cmdRecipes(args []string, stdout, stderr io.Writer) error {
	dir, err := dataDir()
	if err != nil {
		return err
	}
	fs := flag.NewFlagSet("recipes", flag.ContinueOnError)
	out := fs.String("out", "-", "`file` to write (- for standard output)")
	format := fs.String("format", formatCSV, "`format`: csv, text or pratik (for pratik's Film Recipes app)")
	sensorFlag := fs.String("sensor", "", "only variants for these `sensors`, separated by commas, e.g. \"X-Trans V,X-Trans IV\" (default: all; for -format pratik the recipes that work on X-Trans V)")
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
	recipes, err := loadRecipes(*recipesPath)
	if err != nil {
		return err
	}
	exports := recipe.Exports(recipes, sensors)
	if *sensorFlag == "" && *format == formatPratik {
		// The app writes to recent cameras: X-Trans V recipes, and X-Trans
		// IV ones that work on X-Trans V as published or adapted.
		exports = recipe.ExportsForXTransV(recipes)
	}
	switch *format {
	case formatText:
		return writeOut("recipes", *out, stdout, func(w io.Writer) error { return writeRecipesText(w, exports) })
	case formatPratik:
		without := 0
		for _, e := range exports {
			if e.Variant.Description == "" || len(e.Variant.Tags) == 0 {
				without++
			}
		}
		if without > 0 {
			fmt.Fprintf(stderr, "%d of these %d recipes have no author, description or tags; your AI agent can add them: see \"fujitag describe -h\"\n", without, len(exports))
		}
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
// the user's own with the same name (recipe.NameKey), skipping those the app
// has built in with the same settings, and keeping a backup; then it reloads
// the page. See docs/decisions.md D21 and D24.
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
// the recipes to "My recipes" and reloads the page:
// - a recipe already in My recipes under the same name (yours, or from an
//   earlier fujitag import) is replaced;
// - one the app has built in with exactly the same settings is skipped.
// A copy of My recipes from before is kept; to undo, paste:
//   localStorage.setItem('fr.mine', localStorage.getItem('fujitag.backup')); location.reload()
// For your own browser only: don't publish it.
(async () => {
  if (!document.querySelector('#btn-paste')) throw new Error('Open Film Recipes first, then paste this into its console.');
  const add = [
%s
  ];
  // Names compare as in fujitag (recipe.NameKey): case, quotes, dashes and spaces don't matter.
  const key = s => String(s ?? '').toLowerCase().replace(/[\u2019\u2018\u201B\u2032\u00B4\u0060]/g, "'")
    .replace(/[\u201C\u201D\u201E\u2033]/g, '"').replace(/[\u2013\u2014]/g, '-').split(/\s+/).filter(Boolean).join(' ');
  const ours = r => String(r.id).startsWith(%q);
  // The app's built-in recipes, and its own way of reading a recipe's values.
  const fields = ['film', 'grain', 'colorChrome', 'colorChromeBlue', 'smoothSkin', 'wb', 'wbRed', 'wbBlue', 'dr',
    'highlight', 'shadow', 'color', 'sharpness', 'nr', 'clarity', 'monoWC', 'monoMG'];
  let builtIn = [], same = () => false;
  try {
    const [p, l, f] = await Promise.all(['popular', 'recipes', 'fuji'].map(m => import(new URL('js/' + m + '.js', document.baseURI).href)));
    builtIn = [...(p.POPULAR || []), ...(l.LIBRARY || [])];
    same = (a, b) => {
      const x = f.normalizeRecipe(a), y = f.normalizeRecipe(b);
      return fields.every(k => x[k] === y[k]) && (x.wb !== 'kelvin' || x.kelvin === y.kelvin);
    };
  } catch (e) {
    console.warn('fujitag: could not read the built-in recipes, so none are skipped.', e);
  }
  const skipped = add.filter(r => builtIn.some(b => key(b.name) === key(r.name) && same(b, r)));
  const adding = add.filter(r => !skipped.includes(r));
  const names = new Set(adding.map(r => key(r.name)));
  const before = localStorage.getItem('fr.mine') || '[]';
  const mine = JSON.parse(before);
  const replaced = mine.filter(r => !ours(r) && names.has(key(r.name)));
  const kept = mine.filter(r => !ours(r) && !names.has(key(r.name)));
  localStorage.setItem('fujitag.backup', before);
  localStorage.setItem('fr.mine', JSON.stringify([...kept, ...adding]));
  console.log('fujitag: added ' + adding.length + ' recipes; skipped ' + skipped.length + ' the app has built in with the same settings; ' +
    'replaced ' + replaced.length + ' of yours' + (replaced.length ? ' (' + replaced.map(r => r.name).join(', ') + ')' : '') +
    '; kept ' + kept.length + ' of yours.');
  location.reload();
})();
`, len(items), strings.Join(items, ",\n"), recipe.PratikIDPrefix)
	if err != nil {
		return err
	}
	return errors.Join(errs...)
}
