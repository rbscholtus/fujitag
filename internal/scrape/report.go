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
	Details   []Detail         `json:"details,omitempty"` // from fujitag describe
}

// File is the result as recipes.json, with the details of an earlier one.
func (r *Result) File(details []Detail) *File {
	f := &File{
		Generated: r.Time.UTC().Format("2006-01-02T15:04:05Z"),
		Listings:  r.Listings,
		Recipes:   r.Recipes,
		Details:   details,
	}
	f.ApplyDetails()
	return f
}

// JSON encodes recipes.json.
func (f *File) JSON() ([]byte, error) {
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode recipes: %w", err)
	}
	return append(b, '\n'), nil
}

// Report is a Markdown summary for checking a scrape by hand: what failed,
// what needs a name, what couldn't be parsed, what was merged and which
// recipes look alike.
func (r *Result) Report() string {
	w := &reportWriter{}
	w.summary(r)
	w.pageSections(r)
	w.recipeSections(r)
	w.tables(r)
	return w.b.String()
}

type reportWriter struct {
	b strings.Builder
}

func (w *reportWriter) printf(format string, args ...any) {
	fmt.Fprintf(&w.b, format, args...)
}

func (w *reportWriter) section(title, intro string, lines []string) {
	w.printf("## %s (%d)\n\n", title, len(lines))
	if len(lines) == 0 {
		w.printf("None.\n\n")
		return
	}
	if intro != "" {
		w.printf("%s\n\n", intro)
	}
	for _, l := range lines {
		w.printf("- %s\n", l)
	}
	w.printf("\n")
}

func (w *reportWriter) summary(r *Result) {
	fetched, cached, failed, empty, variants := 0, 0, 0, 0, 0
	for _, pg := range r.Pages {
		switch {
		case pg.Err != "":
			failed++
		case len(pg.Found) == 0:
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
	for _, rc := range r.Recipes {
		variants += len(rc.Variants)
	}
	w.printf("# Scrape report\n\n")
	w.printf("Generated %s.\n\n", r.Time.Format("2006-01-02 15:04"))
	w.printf("| | |\n|---|---|\n")
	w.printf("| Listing pages | %d |\n", len(r.Listings))
	w.printf("| Articles | %d (%d fetched, %d from cache) |\n", len(r.Pages), fetched, cached)
	w.printf("| Recipes | %d (%d variants) |\n", len(r.Recipes), variants)
	w.printf("| Failed articles | %d |\n", failed)
	w.printf("| Articles without a recipe | %d |\n\n", empty)
}

func (w *reportWriter) pageSections(r *Result) {
	var failed, empty, several []string
	for _, pg := range r.Pages {
		switch {
		case pg.Err != "":
			failed = append(failed, fmt.Sprintf("<%s>: %s", pg.URL, pg.Err))
		case len(pg.Found) == 0:
			empty = append(empty, fmt.Sprintf("%s <%s>", cmp.Or(pg.Title, "(no title)"), pg.URL))
		case slices.ContainsFunc(pg.Found, func(f Found) bool { return f.Name != pg.Found[0].Name }):
			// Several names; one recipe split per sensor (a setting given
			// per sensor) is under "Recipes with several variants".
			names := make([]string, len(pg.Found))
			for i, f := range pg.Found {
				names[i] = label(f.Name, f.Variant)
			}
			several = append(several, fmt.Sprintf("%s <%s>: %s", pg.Title, pg.URL, strings.Join(names, "; ")))
		}
	}
	w.section("Failed articles", "", failed)
	w.section("Articles without a recipe", "Not a recipe page, or a layout the parser doesn't know. Check, and add an override if needed.", empty)
	w.section("Articles with several recipes", "Check the names; rename in overrides.json if needed.", several)
}

func (w *reportWriter) recipeSections(r *Result) {
	var merged, unparsed, alts, miss []string
	older := 0
	groups := map[string][]string{}
	for _, rc := range r.Recipes {
		if len(rc.Variants) > 1 {
			parts := make([]string, len(rc.Variants))
			for i, v := range rc.Variants {
				parts[i] = fmt.Sprintf("%s <%s>", sensorText(v.Sensors), v.URL)
			}
			merged = append(merged, fmt.Sprintf("**%s**: %s", rc.Name, strings.Join(parts, "; ")))
		}
		for _, v := range rc.Variants {
			l := label(rc.Name, v)
			for _, u := range v.Unparsed {
				unparsed = append(unparsed, fmt.Sprintf("**%s**: `%s`", l, u))
			}
			if a := alternatives(&v.Settings); len(a) > 0 {
				alts = append(alts, fmt.Sprintf("**%s**: %s", l, strings.Join(a, "; ")))
			}
			switch m := missing(&v.Settings); {
			case len(m) == 0:
			case olderCameraGaps(m):
				older++
			default:
				miss = append(miss, fmt.Sprintf("**%s**: no %s", l, strings.Join(m, ", ")))
			}
			fp := Fingerprint(&v.Settings)
			groups[fp] = append(groups[fp], l)
		}
	}
	var same []string
	for _, names := range groups {
		if len(names) > 1 {
			same = append(same, strings.Join(names, " = "))
		}
	}
	slices.Sort(same)
	w.section("Recipes with several variants", "Versions with the same name, merged into one recipe. Check that they really are the same recipe.", merged)
	w.section("Setting lines that couldn't be read", "", unparsed)
	w.section("Recipes with alternatives", "Any of the listed values counts as a match.", alts)
	intro := "Missing settings aren't compared, so these can only give a partial match on cameras that have them."
	if older > 0 {
		intro += fmt.Sprintf(" Not listed: %d variants that only lack FX Blue, Clarity or grain size, which older cameras (X-T3, X-T30, X-H1, ...) don't have.", older)
	}
	w.section("Recipes missing core settings", intro, miss)
	w.section("Different recipes with identical settings", "These can't be told apart from a photo; both names are shown.", same)
}

func (w *reportWriter) tables(r *Result) {
	counts := map[string]int{}
	sensorCounts := map[string]int{}
	for _, rc := range r.Recipes {
		for _, s := range rc.FilmSimulations() {
			counts[s]++
		}
		sensors := rc.SensorList()
		for _, s := range sensors {
			sensorCounts[s]++
		}
		if len(sensors) == 0 {
			sensorCounts["unknown"]++
		}
	}
	w.printf("## Recipes per film simulation\n\n| Film simulation | Recipes |\n|---|---|\n")
	for _, s := range sortedByCount(counts) {
		w.printf("| %s | %d |\n", s, counts[s])
	}
	w.printf("\n## Recipes per sensor\n\n| Sensor | Recipes |\n|---|---|\n")
	for _, s := range append(slices.Clone(recipe.Sensors), "unknown") {
		if sensorCounts[s] > 0 {
			w.printf("| %s | %d |\n", s, sensorCounts[s])
		}
	}

	w.printf("\n## All recipes (%d)\n\n| Recipe | Film simulation | Sensors | Articles |\n|---|---|---|---|\n", len(r.Recipes))
	for _, rc := range r.Recipes {
		links := make([]string, 0, len(rc.Variants))
		for _, v := range rc.Variants {
			links = append(links, fmt.Sprintf("<%s>", v.URL))
		}
		w.printf("| %s | %s | %s | %s |\n", cell(rc.Name), cell(strings.Join(rc.FilmSimulations(), " / ")),
			cell(sensorText(rc.SensorList())), strings.Join(slices.Compact(links), " "))
	}
}

// label names a variant in the report: "Kodachrome 64 [X-Trans IV]".
func label(name string, v *recipe.Variant) string {
	return fmt.Sprintf("%s [%s]", name, sensorText(v.Sensors))
}

func sensorText(sensors []string) string {
	if len(sensors) == 0 {
		return "sensor unknown"
	}
	return strings.Join(sensors, ", ")
}

func sortedByCount(counts map[string]int) []string {
	return slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})
}

// cell escapes text for a Markdown table cell.
func cell(s string) string {
	return strings.ReplaceAll(s, "|", `\|`)
}

// Fingerprint is a variant's settings without the informational fields, for
// spotting variants that can't be told apart.
func Fingerprint(s *recipe.Settings) string {
	c := *s
	c.ISO, c.Exposure, c.Unparsed = "", "", nil
	b, err := json.Marshal(c)
	if err != nil {
		return "error: " + err.Error()
	}
	return string(b)
}

func alternatives(rc *recipe.Settings) []string {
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

// olderCameraGaps reports whether the missing settings are only ones older
// cameras don't have.
func olderCameraGaps(missing []string) bool {
	for _, m := range missing {
		if m != "FX blue" && m != "clarity" && m != "grain size" {
			return false
		}
	}
	return true
}

func missing(rc *recipe.Settings) []string {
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
