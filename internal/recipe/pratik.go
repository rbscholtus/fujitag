package recipe

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// PratikRecipe is a recipe in the form of pratik's Film Recipes app
// (https://github.com/pratik2358/fuji-recipes, web/js/fuji.js
// DEFAULT_RECIPE), as stored under its "My recipes" in the browser's
// localStorage key fr.mine. See docs/decisions.md D21.
type PratikRecipe struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	Tags            []string `json:"tags"`
	By              string   `json:"by"`
	Site            string   `json:"site"`
	URL             string   `json:"url,omitempty"`
	Film            string   `json:"film"`
	Grain           string   `json:"grain"`
	ColorChrome     string   `json:"colorChrome"`
	ColorChromeBlue string   `json:"colorChromeBlue"`
	SmoothSkin      string   `json:"smoothSkin"`
	WB              string   `json:"wb"`
	Kelvin          int      `json:"kelvin"`
	WBRed           int      `json:"wbRed"`
	WBBlue          int      `json:"wbBlue"`
	DR              string   `json:"dr"`
	Highlight       float64  `json:"highlight"`
	Shadow          float64  `json:"shadow"`
	Color           int      `json:"color"`
	Sharpness       int      `json:"sharpness"`
	NR              int      `json:"nr"`
	Clarity         int      `json:"clarity"`
	MonoWC          int      `json:"monoWC"`
	MonoMG          int      `json:"monoMG"`
	ISO             string   `json:"iso"`
	Exposure        string   `json:"exposure"`
}

// PratikIDPrefix starts the id of every recipe fujitag exports to pratik's
// app, so a new import can replace the previous one.
const PratikIDPrefix = "fujitag-"

// pratikFilms maps fujitag's film simulation names to the app's ids.
var pratikFilms = map[string]string{ //nolint:gosec // film simulation names, not credentials
	"Provia": "provia", "Velvia": "velvia", "Astia": "astia", "Classic Chrome": "classic-chrome",
	"Reala Ace": "reala-ace", "Pro Neg. Hi": "pro-neg-hi", "Pro Neg. Std": "pro-neg-std",
	"Classic Negative": "classic-neg", "Nostalgic Neg.": "nostalgic-neg",
	"Eterna": "eterna", "Eterna Bleach Bypass": "eterna-bleach",
	"Acros": "acros", "Acros+Ye": "acros-ye", "Acros+R": "acros-r", "Acros+G": "acros-g",
	"Monochrome": "monochrome", "Monochrome+Ye": "monochrome-ye", "Monochrome+R": "monochrome-r", "Monochrome+G": "monochrome-g",
	"Sepia": "sepia",
}

// pratikWB maps fujitag's white balance modes to the app's ids.
var pratikWB = map[string]string{
	WhiteBalanceAuto: "auto", WhiteBalanceAutoWhitePriority: "auto-white", WhiteBalanceAutoAmbience: "auto-ambience",
	WhiteBalanceDaylight: "daylight", WhiteBalanceShade: "shade",
	WhiteBalanceFluorescent1: "fluorescent-1", WhiteBalanceFluorescent2: "fluorescent-2", WhiteBalanceFluorescent3: "fluorescent-3",
	WhiteBalanceIncandescent: "incandescent", WhiteBalanceUnderwater: "underwater", WhiteBalanceKelvin: "kelvin",
}

// Pratik is the export in the form of pratik's app. The app holds one value
// per setting, so each setting gets its first value; alternatives and
// settings the app doesn't have are named in the description. An X-Trans IV
// variant is adapted for X-Trans V (AdaptForXTransV), because the app writes
// to X-Trans V cameras. A setting the recipe doesn't give keeps the app's
// default. A recipe with a description of its own gets that first, followed
// only by the notes that matter when using it. It fails for a film simulation the app doesn't know.
func (e Export) Pratik() (PratikRecipe, error) {
	v := e.Variant
	sensors := strings.Join(v.Sensors, ", ")
	if sensors == "" {
		sensors = "Fujifilm"
	}
	about, author := v.Description, v.Author
	desc := []string{sensors + " recipe, imported with fujitag."}
	if about != "" {
		if !strings.ContainsAny(about[len(about)-1:], ".!?") {
			about += "."
		}
		desc[0] = about
	}
	if av := e.Recipe.AdaptForXTransV(v); av != nil {
		v = av
		if about != "" {
			desc = append(desc, "Adapted for X-Trans V: Color Chrome FX Blue one step lower.")
		} else {
			desc[0] = sensors + " recipe, adapted for X-Trans V (Color Chrome FX Blue one step lower), imported with fujitag."
		}
	} else if about == "" && !slices.Contains(v.Sensors, "X-Trans V") && slices.Contains(v.Sensors, "X-Trans IV") && !usesAdaptedSim(v) {
		desc[0] = sensors + " recipe, which works on X-Trans V as published, imported with fujitag."
	}
	s := v.Settings
	p := PratikRecipe{
		ID: PratikIDPrefix + slug(e.Name), Name: e.Name, By: author, Site: siteName(v.URL), URL: v.URL,
		Grain: "off", ColorChrome: "off", ColorChromeBlue: "off", SmoothSkin: "off",
		WB: "auto", Kelvin: 5500, DR: "100", ISO: s.ISO, Exposure: s.Exposure,
	}
	film, ok := pratikFilms[first(s.FilmSimulation)]
	if !ok {
		return p, fmt.Errorf("%s: film simulation %q isn't in Film Recipes", e.Name, first(s.FilmSimulation))
	}
	p.Film = film
	// The app's cards show the first three tags after "color" (but count
	// "bw"). There is no "fujitag" tag: My recipes shows the imports, and a
	// tag on every recipe would only add a filter button that does the same.
	p.Tags = []string{"color"}
	if isMonochrome(first(s.FilmSimulation)) {
		p.Tags[0] = "bw"
	}
	p.Tags = append(p.Tags, e.Variant.Tags...)
	if r := first(s.GrainRoughness); r != "" && r != "Off" {
		size := first(s.GrainSize)
		if size == "" {
			size = "Small"
		}
		p.Grain = strings.ToLower(r + "-" + size)
	}
	if c := first(s.ColorChromeEffect); c != "" {
		p.ColorChrome = strings.ToLower(c)
	}
	if c := first(s.ColorChromeFXBlue); c != "" {
		p.ColorChromeBlue = strings.ToLower(c)
	}
	if wb, ok := pratikWB[first(s.WhiteBalance)]; ok {
		p.WB = wb
	}
	if len(s.Kelvin) > 0 {
		p.Kelvin = s.Kelvin[0]
	}
	if d := first(s.DynamicRange); d != "" {
		p.DR = strings.ToLower(d)
	}
	p.WBRed, p.WBBlue = firstOf(s.WBShiftRed), firstOf(s.WBShiftBlue)
	p.Highlight, p.Shadow = firstOf(s.Highlight), firstOf(s.Shadow)
	p.Color, p.Sharpness, p.NR, p.Clarity = firstOf(s.Color), firstOf(s.Sharpness), firstOf(s.NoiseReduction), firstOf(s.Clarity)
	p.MonoWC, p.MonoMG = firstOf(s.MonoWarmCool), firstOf(s.MonoMagentaGreen)

	if d := first(s.DRangePriority); d != "" && d != "Off" {
		desc = append(desc, "Set D-Range Priority "+d+" on the camera by hand.")
	}
	var alts []string
	for _, a := range []struct {
		label  string
		values []string
	}{
		{"Film Simulation", s.FilmSimulation}, {"Dynamic Range", s.DynamicRange},
		{"Color Chrome Effect", s.ColorChromeEffect}, {"Color Chrome FX Blue", s.ColorChromeFXBlue},
		{"White Balance", s.WhiteBalance},
	} {
		if len(a.values) > 1 {
			alts = append(alts, a.label+" "+strings.Join(a.values, " or "))
		}
	}
	if len(alts) > 0 {
		desc = append(desc, "The recipe allows: "+strings.Join(alts, "; ")+".")
	}
	p.Description = strings.Join(desc, " ")
	return p, nil
}

func isMonochrome(sim string) bool {
	return strings.HasPrefix(sim, "Acros") || strings.HasPrefix(sim, "Monochrome") || sim == "Sepia"
}

// siteName is the name of the site an article is on: "Fuji X Weekly" for
// fujixweekly.com, otherwise the host.
func siteName(u string) string {
	p, err := url.Parse(u)
	if err != nil || p.Host == "" {
		return ""
	}
	host := strings.TrimPrefix(p.Host, "www.")
	if host == "fujixweekly.com" {
		return "Fuji X Weekly"
	}
	return host
}

func first(vs []string) string {
	if len(vs) == 0 {
		return ""
	}
	return vs[0]
}

func firstOf[T int | float64](vs []T) T {
	var zero T
	if len(vs) == 0 {
		return zero
	}
	return vs[0]
}

// slug is s in lower case with every run of other characters as one "-".
func slug(s string) string {
	var b strings.Builder
	dash := false
	for _, c := range strings.ToLower(s) {
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
			b.WriteRune(c)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}
