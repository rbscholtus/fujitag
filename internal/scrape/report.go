package scrape

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/rbscholtus/fujitag/internal/recipe"
)

// File is the recipes.json format.
type File struct {
	Generated string           `json:"generated"`
	Listings  []string         `json:"listings"`
	Recipes   []*recipe.Recipe `json:"recipes"`
}

// JSON encodes the result as recipes.json.
func (r *Result) JSON() ([]byte, error) {
	f := File{
		Generated: r.Time.UTC().Format("2006-01-02T15:04:05Z"),
		Listings:  r.Listings,
		Recipes:   r.Recipes,
	}
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode recipes: %w", err)
	}
	return append(b, '\n'), nil
}

// Report is a Markdown summary for checking a scrape by hand: what failed,
// what needs a name, what couldn't be parsed and which recipes look alike.
func (r *Result) Report() string {
	var b strings.Builder
	p := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }

	fetched, cached, failed, empty := 0, 0, 0, 0
	for _, pg := range r.Pages {
		switch {
		case pg.Err != "":
			failed++
		case len(pg.Recipes) == 0:
			empty++
		}
		if pg.Err == "" {
			if pg.Cached {
				cached++
			} else {
				fetched++
			}
		}
	}

	p("# Scrape report\n\n")
	p("Generated %s.\n\n", r.Time.Format("2006-01-02 15:04"))
	p("| | |\n|---|---|\n")
	p("| Listing pages | %d |\n", len(r.Listings))
	p("| Articles | %d (%d fetched, %d from cache) |\n", len(r.Pages), fetched, cached)
	p("| Recipes | %d |\n", len(r.Recipes))
	p("| Failed articles | %d |\n", failed)
	p("| Articles without a recipe | %d |\n\n", empty)

	section := func(title, intro string, lines []string) {
		p("## %s (%d)\n\n", title, len(lines))
		if len(lines) == 0 {
			p("None.\n\n")
			return
		}
		if intro != "" {
			p("%s\n\n", intro)
		}
		for _, l := range lines {
			p("- %s\n", l)
		}
		p("\n")
	}

	var lines []string
	for _, pg := range r.Pages {
		if pg.Err != "" {
			lines = append(lines, fmt.Sprintf("<%s>: %s", pg.URL, pg.Err))
		}
	}
	section("Failed articles", "", lines)

	lines = nil
	for _, pg := range r.Pages {
		if pg.Err == "" && len(pg.Recipes) == 0 {
			lines = append(lines, fmt.Sprintf("%s <%s>", cmp.Or(pg.Title, "(no title)"), pg.URL))
		}
	}
	section("Articles without a recipe", "Not a recipe page, or a layout the parser doesn't know. Check, and add an override if needed.", lines)

	lines = nil
	for _, pg := range r.Pages {
		if len(pg.Recipes) > 1 {
			names := make([]string, len(pg.Recipes))
			for i, rc := range pg.Recipes {
				names[i] = rc.Name
			}
			lines = append(lines, fmt.Sprintf("%s <%s>: %s", pg.Title, pg.URL, strings.Join(names, "; ")))
		}
	}
	section("Articles with several recipes", "Check the names; rename in overrides.json if needed.", lines)

	lines = nil
	for _, pg := range r.Pages {
		if len(pg.Skipped) > 0 {
			lines = append(lines, fmt.Sprintf("%s <%s>: %s", pg.Title, pg.URL, strings.Join(pg.Skipped, "; ")))
		}
	}
	section("Versions for other sensors (skipped)", "The article gives the recipe in several versions; only the one for the chosen sensor is kept.", lines)

	lines = nil
	for _, rc := range r.Recipes {
		for _, u := range rc.Unparsed {
			lines = append(lines, fmt.Sprintf("**%s**: `%s`", rc.Name, u))
		}
	}
	section("Setting lines that couldn't be read", "", lines)

	lines = nil
	for _, rc := range r.Recipes {
		if alts := alternatives(rc); len(alts) > 0 {
			lines = append(lines, fmt.Sprintf("**%s**: %s", rc.Name, strings.Join(alts, "; ")))
		}
	}
	section("Recipes with alternatives", "Any of the listed values counts as a match.", lines)

	lines = nil
	for _, rc := range r.Recipes {
		if miss := missing(rc); len(miss) > 0 {
			lines = append(lines, fmt.Sprintf("**%s**: no %s", rc.Name, strings.Join(miss, ", ")))
		}
	}
	section("Recipes missing core settings", "Missing settings are ignored when matching, so these match more loosely.", lines)

	groups := map[string][]string{}
	for _, rc := range r.Recipes {
		fp := Fingerprint(rc)
		groups[fp] = append(groups[fp], rc.Name)
	}
	lines = nil
	for _, names := range groups {
		if len(names) > 1 {
			lines = append(lines, strings.Join(names, " = "))
		}
	}
	slices.Sort(lines)
	section("Recipes with identical settings", "These can't be told apart from a photo; both names are shown.", lines)

	counts := map[string]int{}
	for _, rc := range r.Recipes {
		for _, s := range rc.FilmSimulation {
			counts[s]++
		}
	}
	p("## Recipes per film simulation\n\n| Film simulation | Recipes |\n|---|---|\n")
	sims := slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})
	for _, s := range sims {
		p("| %s | %d |\n", s, counts[s])
	}

	p("\n## All recipes (%d)\n\n| Recipe | Film simulation | Source | Article |\n|---|---|---|---|\n", len(r.Recipes))
	for _, rc := range r.Recipes {
		p("| %s | %s | %s | <%s> |\n", cell(rc.Name), cell(strings.Join(rc.FilmSimulation, " / ")), rc.Source, rc.URL)
	}
	return b.String()
}

// cell escapes text for a Markdown table cell.
func cell(s string) string {
	return strings.ReplaceAll(s, "|", `\|`)
}

// Fingerprint is the recipe's settings without name, links and the
// informational fields, for spotting recipes that can't be told apart.
func Fingerprint(rc *recipe.Recipe) string {
	c := *rc
	c.Name, c.URL, c.Source, c.ISO, c.Exposure, c.Unparsed = "", "", "", "", "", nil
	b, err := json.Marshal(c)
	if err != nil {
		return "error: " + err.Error()
	}
	return string(b)
}

func alternatives(rc *recipe.Recipe) []string {
	var out []string
	add := func(name string, n int, vals any) {
		if n > 1 {
			out = append(out, fmt.Sprintf("%s %v", name, vals))
		}
	}
	add("film simulation", len(rc.FilmSimulation), rc.FilmSimulation)
	add("dynamic range", len(rc.DynamicRange), rc.DynamicRange)
	add("D-range priority", len(rc.DRangePriority), rc.DRangePriority)
	add("grain", len(rc.GrainRoughness), rc.GrainRoughness)
	add("grain size", len(rc.GrainSize), rc.GrainSize)
	add("color chrome", len(rc.ColorChromeEffect), rc.ColorChromeEffect)
	add("FX blue", len(rc.ColorChromeFXBlue), rc.ColorChromeFXBlue)
	add("highlight", len(rc.Highlight), rc.Highlight)
	add("shadow", len(rc.Shadow), rc.Shadow)
	add("color", len(rc.Color), rc.Color)
	add("sharpness", len(rc.Sharpness), rc.Sharpness)
	add("noise reduction", len(rc.NoiseReduction), rc.NoiseReduction)
	add("clarity", len(rc.Clarity), rc.Clarity)
	return out
}

func missing(rc *recipe.Recipe) []string {
	var out []string
	bw := len(rc.FilmSimulation) > 0 && (strings.HasPrefix(rc.FilmSimulation[0], "Acros") ||
		strings.HasPrefix(rc.FilmSimulation[0], "Monochrome") || rc.FilmSimulation[0] == "Sepia")
	check := func(name string, n int) {
		if n == 0 {
			out = append(out, name)
		}
	}
	check("white balance", len(rc.WhiteBalance))
	check("dynamic range", len(rc.DynamicRange)+len(rc.DRangePriority))
	if len(rc.DRangePriority) == 0 {
		// D-Range Priority sets highlight and shadow itself.
		check("highlight", len(rc.Highlight))
		check("shadow", len(rc.Shadow))
	}
	if !bw {
		check("color", len(rc.Color))
		check("color chrome effect", len(rc.ColorChromeEffect))
		check("FX blue", len(rc.ColorChromeFXBlue))
	}
	check("grain", len(rc.GrainRoughness))
	check("sharpness", len(rc.Sharpness))
	check("noise reduction", len(rc.NoiseReduction))
	check("clarity", len(rc.Clarity))
	return out
}
