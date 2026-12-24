package match

import (
	"fmt"
	"strings"

	"github.com/rbscholtus/fujitag/internal/photo"
	"github.com/rbscholtus/fujitag/internal/recipe"
)

// VariantText names the matched variant, e.g. "X-Trans IV" or "X-Trans IV,
// adapted for X-Trans V", as written to the fujitag:Variant field.
func VariantText(c Candidate) string {
	t := strings.Join(c.Variant.Sensors, ", ")
	if c.Adapted {
		t += ", adapted for X-Trans V"
	}
	return t
}

// Description is what the photo's description says about the recipe, one
// string per line: "Recipe: Kodak Gold 200 (Classic Chrome)", for a partial
// match followed by what differs, or "Film Sim: Velvia" without a recipe. The
// settings line comes after these. See docs/requirements.md R8.
func Description(res Result, sh *photo.Shot) []string {
	sim := first(sh.FilmSimulation)
	if len(res.Matches) == 0 {
		return []string{"Film Sim: " + sim}
	}
	names := make([]string, len(res.Matches))
	for i, c := range res.Matches {
		names[i] = c.Recipe.Name
	}
	recipeLine := strings.Join(names, " / ") + " (" + sim + ")"
	if res.Kind != Partial {
		return []string{"Recipe: " + recipeLine}
	}
	lines := []string{"Recipe: Like " + recipeLine}
	if diffs := res.Matches[0].Diffs; len(diffs) > 0 {
		lines = append(lines, "Differs: "+strings.Join(diffs, ", "))
	}
	return lines
}

// Note explains a result for a dry run: HDR shots, sparse recipes and near
// misses. Never written to the photo.
func Note(res Result, sh *photo.Shot) string {
	var notes []string
	if sh.HDR {
		notes = append(notes, "HDR (the camera sets DR)")
	}
	if len(res.Matches) > 0 && res.Matches[0].Adapted {
		notes = append(notes, "X-Trans IV recipe adapted for X-Trans V (FX Blue one step lower)")
	}
	if len(res.Matches) > 0 && res.Matches[0].Sparse {
		notes = append(notes, "the recipe doesn't specify every setting this camera has")
	}
	if n := res.NearMiss; n != nil {
		name := n.Recipe.Name
		if n.Adapted {
			name += " (" + VariantText(*n) + ")"
		}
		diffs := append([]string{"film simulation (recipe " + strings.Join(n.Variant.FilmSimulation, " or ") + ")"}, n.Diffs...)
		notes = append(notes, fmt.Sprintf("close to %s except: %s", name, strings.Join(diffs, ", ")))
	}
	return strings.Join(notes, "; ")
}

// SettingsStyle chooses how settings are written: in full, the way Fuji X
// Weekly articles write them, or abbreviated for a short line.
type SettingsStyle int

// Settings styles.
const (
	// FullSettings: "Film Simulation: Classic Chrome; Dynamic Range: DR400;
	// ...", which recipe.ParseLines reads back.
	FullSettings SettingsStyle = iota
	// ShortSettings: "DR400 · H -1.5 S +0.5 · Color +3 ...", without the
	// film simulation.
	ShortSettings
)

// FormatSettings writes settings in the given style.
func FormatSettings(s *recipe.Settings, style SettingsStyle) string {
	if style == ShortSettings {
		return ShortSettingsText(s)
	}
	return SettingsText(s)
}

// ShortSettingsText is a compact one-line form of the settings, without the
// film simulation, which the line above it in the description names, e.g.
// "DR400 · H -1.5 S +0.5 · Color +3 · Sharp -2 · NR -4 ·
// Clarity -2 · Grain Strong Small · CCE Weak · FX Blue Off · WB Daylight +4R -5B".
func ShortSettingsText(s *recipe.Settings) string {
	var parts []string
	if len(s.DRangePriority) > 0 && s.DRangePriority[0] != "Off" {
		parts = append(parts, "DRP "+s.DRangePriority[0])
	} else if len(s.DynamicRange) > 0 {
		dr := drText(s.DynamicRange[0])
		if dr == "Auto" {
			dr = "DR Auto"
		}
		parts = append(parts, dr)
	}
	var tone []string
	if len(s.Highlight) > 0 {
		tone = append(tone, "H "+signedF(s.Highlight[0]))
	}
	if len(s.Shadow) > 0 {
		tone = append(tone, "S "+signedF(s.Shadow[0]))
	}
	if len(tone) > 0 {
		parts = append(parts, strings.Join(tone, " "))
	}
	ints := []struct {
		label string
		v     []int
	}{
		{"Color", s.Color}, {"Sharp", s.Sharpness}, {"NR", s.NoiseReduction}, {"Clarity", s.Clarity},
		{"WC", s.MonoWarmCool}, {"MG", s.MonoMagentaGreen},
	}
	for _, i := range ints {
		if len(i.v) > 0 {
			parts = append(parts, i.label+" "+signed(i.v[0]))
		}
	}
	if len(s.GrainRoughness) > 0 {
		g := "Grain " + s.GrainRoughness[0]
		if len(s.GrainSize) > 0 {
			g += " " + s.GrainSize[0]
		}
		parts = append(parts, g)
	}
	if len(s.ColorChromeEffect) > 0 {
		parts = append(parts, "CCE "+s.ColorChromeEffect[0])
	}
	if len(s.ColorChromeFXBlue) > 0 {
		parts = append(parts, "FX Blue "+s.ColorChromeFXBlue[0])
	}
	if len(s.WhiteBalance) > 0 {
		parts = append(parts, "WB "+wbText(*s))
	}
	return strings.Join(parts, " · ")
}

// SettingsText is the photo's settings in the form Fuji X Weekly articles use,
// one "Label: value" per setting joined with "; ", as written to the
// fujitag:Settings field. recipe.ParseLines reads it back.
//
//	Film Simulation: Classic Chrome; Dynamic Range: DR400; Highlight: -1.5; ...
func SettingsText(s *recipe.Settings) string {
	return strings.Join(SettingsLines(s, false), "; ")
}

// SettingsLines are settings as "Label: value" lines in the order Fuji X
// Weekly articles list them, with the first value of each setting. With
// alternatives, a setting's other values follow in brackets, the way
// articles write them: "Color Chrome FX Blue: Weak (or Off)". Both
// recipe.ParseLines and pratik's Film Recipes app read either form.
func SettingsLines(s *recipe.Settings, alternatives bool) []string {
	var lines []string
	add := func(label string, values []string) {
		if len(values) == 0 {
			return
		}
		v := values[0]
		if alternatives && len(values) > 1 {
			v += " (or " + strings.Join(values[1:], ", ") + ")"
		}
		lines = append(lines, label+": "+v)
	}
	each := func(vs []string, f func(string) string) []string {
		out := make([]string, len(vs))
		for i, v := range vs {
			out[i] = f(v)
		}
		return out
	}
	floats := func(vs []float64) []string {
		out := make([]string, len(vs))
		for i, v := range vs {
			out[i] = signedF(v)
		}
		return out
	}
	ints := func(vs []int) []string {
		out := make([]string, len(vs))
		for i, v := range vs {
			out[i] = signed(v)
		}
		return out
	}
	lines = append(lines, "Film Simulation: "+first(s.FilmSimulation))
	if alternatives && len(s.FilmSimulation) > 1 {
		lines[0] += " (or " + strings.Join(s.FilmSimulation[1:], ", ") + ")"
	}
	if len(s.DRangePriority) > 0 && s.DRangePriority[0] != "Off" {
		add("D-Range Priority", s.DRangePriority)
	} else {
		add("Dynamic Range", each(s.DynamicRange, drText))
	}
	if len(s.GrainRoughness) > 0 {
		g := s.GrainRoughness[0]
		if len(s.GrainSize) > 0 {
			g += ", " + s.GrainSize[0]
		}
		add("Grain Effect", []string{g})
	}
	add("Color Chrome Effect", s.ColorChromeEffect)
	add("Color Chrome FX Blue", s.ColorChromeFXBlue)
	if len(s.WhiteBalance) > 0 {
		add("White Balance", []string{wbArticle(s)})
	}
	add("Highlight", floats(s.Highlight))
	add("Shadow", floats(s.Shadow))
	add("Color", ints(s.Color))
	add("Sharpness", ints(s.Sharpness))
	add("High ISO NR", ints(s.NoiseReduction))
	add("Clarity", ints(s.Clarity))
	// Older cameras and recipes give only warm/cool.
	var mono []string
	if len(s.MonoWarmCool) > 0 {
		mono = append(mono, "WC "+signed(s.MonoWarmCool[0]))
	}
	if len(s.MonoMagentaGreen) > 0 {
		mono = append(mono, "MG "+signed(s.MonoMagentaGreen[0]))
	}
	if len(mono) > 0 {
		add("Monochromatic Color", []string{strings.Join(mono, " & ")})
	}
	return lines
}

// wbArticle is a white balance as articles write it: "Daylight, +4 Red & -5
// Blue", "5800K, +1 Red & -3 Blue".
func wbArticle(s *recipe.Settings) string {
	t := s.WhiteBalance[0]
	if t == recipe.WhiteBalanceKelvin && len(s.Kelvin) > 0 {
		t = fmt.Sprintf("%dK", s.Kelvin[0])
	}
	if len(s.WBShiftRed) > 0 && len(s.WBShiftBlue) > 0 {
		t += fmt.Sprintf(", %s Red & %s Blue", signed(s.WBShiftRed[0]), signed(s.WBShiftBlue[0]))
	}
	return t
}

// wbText is "Daylight +4R -5B", "Kelvin 5800K +1R -3B" or, for a recipe
// with alternatives, its first ones.
func wbText(s recipe.Settings) string {
	if len(s.WhiteBalance) == 0 {
		return "?"
	}
	t := strings.Join(s.WhiteBalance, " or ")
	if len(s.Kelvin) > 0 && s.WhiteBalance[0] == recipe.WhiteBalanceKelvin {
		t += fmt.Sprintf(" %dK", s.Kelvin[0])
	}
	if len(s.WBShiftRed) > 0 && len(s.WBShiftBlue) > 0 {
		t += fmt.Sprintf(" %sR %sB", signed(s.WBShiftRed[0]), signed(s.WBShiftBlue[0]))
	}
	return t
}
