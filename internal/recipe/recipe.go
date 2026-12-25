// Package recipe holds the Fujifilm film simulation recipe model and turns the
// text of a recipe article ("Film Simulation: Classic Chrome", "Highlight:
// -1.5", ...) into it. See docs/recipes.md for the format and the value
// vocabulary.
package recipe

import "slices"

// Recipe is one film simulation recipe, e.g. "Kodachrome 64", with one or
// more variants: the versions of its settings published for different sensor
// generations (X-Trans V, X-Trans IV, ...). Most recipes have one variant.
type Recipe struct {
	Name     string     `json:"name"`
	Variants []*Variant `json:"variants"`
}

// Variant is one published version of a recipe: the sensors it's for, where it
// came from, and its full settings.
type Variant struct {
	Sensors []string `json:"sensors,omitempty"` // e.g. ["X-Trans V"]; empty if unknown
	URL     string   `json:"url,omitempty"`
	Source  string   `json:"source,omitempty"` // "listing", "extra" or "override"

	// Who made the recipe and what it looks like; empty if not known. Kept
	// in the details list of recipes.json (scrape.Detail), not here.
	Author      string   `json:"-"`
	Description string   `json:"-"`
	Tags        []string `json:"-"` // from recipe.Tags, most relevant first

	Settings //nolint:embeddedstructfieldcheck // listed last so sensors and URL come first in recipes.json
}

// Settings are the camera settings of a recipe variant.
//
// Every setting is a list of accepted values. An empty list means the recipe
// doesn't say; more than one value means the article gives alternatives
// ("Color Chrome FX Blue: Weak (or Off)"). Matching treats any listed value
// as a match.
type Settings struct {
	FilmSimulation []string `json:"film_simulation"`
	DynamicRange   []string `json:"dynamic_range,omitempty"`    // Auto, 100, 200, 400
	DRangePriority []string `json:"d_range_priority,omitempty"` // Off, Auto, Weak, Strong

	GrainRoughness []string `json:"grain_roughness,omitempty"` // Off, Weak, Strong
	GrainSize      []string `json:"grain_size,omitempty"`      // Small, Large

	ColorChromeEffect []string `json:"color_chrome_effect,omitempty"` // Off, Weak, Strong
	ColorChromeFXBlue []string `json:"color_chrome_fx_blue,omitempty"`

	WhiteBalance []string  `json:"white_balance,omitempty"` // see WhiteBalance* constants
	Kelvin       []int     `json:"kelvin,omitempty"`        // only with WhiteBalance Kelvin
	WBShiftRed   []int     `json:"wb_shift_red,omitempty"`
	WBShiftBlue  []int     `json:"wb_shift_blue,omitempty"`
	Highlight    []float64 `json:"highlight,omitempty"`
	Shadow       []float64 `json:"shadow,omitempty"`

	Color          []int `json:"color,omitempty"`
	Sharpness      []int `json:"sharpness,omitempty"`
	NoiseReduction []int `json:"noise_reduction,omitempty"`
	Clarity        []int `json:"clarity,omitempty"`

	// Monochromatic Color (B&W recipes): warm/cool and magenta/green.
	MonoWarmCool     []int `json:"mono_warm_cool,omitempty"`
	MonoMagentaGreen []int `json:"mono_magenta_green,omitempty"`

	// Informational only; never used for matching.
	ISO      string `json:"iso,omitempty"`
	Exposure string `json:"exposure,omitempty"`

	// Setting lines that were recognised but whose value couldn't be parsed,
	// as "Key: value". Reported by the scraper; empty for a clean parse.
	Unparsed []string `json:"unparsed,omitempty"`
}

// White balance modes, as used in Recipe.WhiteBalance.
const (
	WhiteBalanceAuto              = "Auto"
	WhiteBalanceAutoWhitePriority = "Auto White Priority"
	WhiteBalanceAutoAmbience      = "Auto Ambience Priority"
	WhiteBalanceDaylight          = "Daylight"
	WhiteBalanceShade             = "Shade"
	WhiteBalanceFluorescent1      = "Fluorescent 1"
	WhiteBalanceFluorescent2      = "Fluorescent 2"
	WhiteBalanceFluorescent3      = "Fluorescent 3"
	WhiteBalanceIncandescent      = "Incandescent"
	WhiteBalanceUnderwater        = "Underwater"
	WhiteBalanceKelvin            = "Kelvin"
)

// FilmSimulations lists the canonical film simulation names, in the order of
// the X-T5 menu. Colour first, then black and white.
var FilmSimulations = []string{
	"Provia", "Velvia", "Astia", "Classic Chrome", "Reala Ace",
	"Pro Neg. Hi", "Pro Neg. Std", "Classic Negative", "Nostalgic Neg.",
	"Eterna", "Eterna Bleach Bypass",
	"Acros", "Acros+Ye", "Acros+R", "Acros+G",
	"Monochrome", "Monochrome+Ye", "Monochrome+R", "Monochrome+G",
	"Sepia",
}

// Sensors lists the sensor generations, as used in Variant.Sensors, newest
// first.
var Sensors = []string{"X-Trans V", "X-Trans IV", "X-Trans III", "X-Trans II", "X-Trans I", "GFX"}

// FilmSimulations returns the film simulations of all variants, without
// duplicates.
func (r *Recipe) FilmSimulations() []string {
	var out []string
	for _, v := range r.Variants {
		for _, s := range v.FilmSimulation {
			if !slices.Contains(out, s) {
				out = append(out, s)
			}
		}
	}
	return out
}

// SensorList returns the sensors of all variants, newest first.
func (r *Recipe) SensorList() []string {
	var out []string
	for _, s := range Sensors {
		for _, v := range r.Variants {
			if slices.Contains(v.Sensors, s) && !slices.Contains(out, s) {
				out = append(out, s)
			}
		}
	}
	return out
}

// SettingCount returns how many settings the recipe specifies. Used to tell a
// real recipe block from a stray "Key: value" line in an article.
func (r *Settings) SettingCount() int {
	n := 0
	for _, l := range []int{
		len(r.FilmSimulation), len(r.DynamicRange), len(r.DRangePriority),
		len(r.GrainRoughness), len(r.ColorChromeEffect), len(r.ColorChromeFXBlue),
		len(r.WhiteBalance), len(r.Highlight), len(r.Shadow), len(r.Color),
		len(r.Sharpness), len(r.NoiseReduction), len(r.Clarity),
		len(r.MonoWarmCool),
	} {
		if l > 0 {
			n++
		}
	}
	return n
}
