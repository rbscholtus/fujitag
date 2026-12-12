// Package photo reads the camera settings of a Fujifilm photo from the
// numbers ExifTool reports for its MakerNote (exiftool -j -n), and turns them
// into recipe settings. See docs/matching.md for the tags and their encodings.
package photo

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/rbscholtus/fujitag/internal/recipe"
)

// Tags are the ExifTool tags fujitag reads, without group names.
var Tags = []string{
	"Model", "FilmMode", "Saturation", "HighlightTone", "ShadowTone",
	"Sharpness", "NoiseReduction", "Clarity",
	"GrainEffectRoughness", "GrainEffectSize",
	"ColorChromeEffect", "ColorChromeFXBlue",
	"WhiteBalance", "WhiteBalanceFineTune", "ColorTemperature",
	"DynamicRangeSetting", "DevelopmentDynamicRange",
	"DRangePriority", "DRangePriorityAuto", "DRangePriorityFixed",
	"BWAdjustment", "BWMagentaGreen", "PictureMode",
}

// Shot is one photo's settings.
type Shot struct {
	File    string
	Model   string   // e.g. "X-T5"
	Sensors []string // sensor generation of the camera, e.g. ["X-Trans V"]
	HDR     bool     // taken in HDR mode; the camera chose the dynamic range

	// Settings has at most one value per setting. A setting the photo
	// doesn't record (an older camera, or a B&W film simulation's colour)
	// is empty.
	recipe.Settings //nolint:embeddedstructfieldcheck // the settings read best after the photo's identity
}

// Tag values of the Fujifilm MakerNote (ExifTool's numbers with -n).
var (
	filmModes = map[int]string{
		0x000: "Provia", 0x120: "Astia", 0x200: "Velvia", 0x400: "Velvia",
		0x500: "Pro Neg. Std", 0x501: "Pro Neg. Hi", 0x600: "Classic Chrome",
		0x700: "Eterna", 0x800: "Classic Negative", 0x900: "Eterna Bleach Bypass",
		0xa00: "Nostalgic Neg.", 0xb00: "Reala Ace",
	}
	// Saturation holds Color for colour film simulations, and the film
	// simulation itself for black and white ones.
	saturationColor = map[int]int{
		0x000: 0, 0x080: 1, 0x100: 2, 0x0c0: 3, 0x0e0: 4,
		0x180: -1, 0x400: -2, 0x4c0: -3, 0x4e0: -4,
	}
	saturationBW = map[int]string{
		0x300: "Monochrome", 0x301: "Monochrome+R", 0x302: "Monochrome+Ye", 0x303: "Monochrome+G",
		0x310: "Sepia",
		0x500: "Acros", 0x501: "Acros+R", 0x502: "Acros+Ye", 0x503: "Acros+G",
	}
	sharpness = map[int]int{
		0x00: -4, 0x01: -3, 0x02: -2, 0x82: -1, 0x03: 0, 0x84: 1, 0x04: 2, 0x05: 3, 0x06: 4,
	}
	noiseReduction = map[int]int{
		0x000: 0, 0x180: 1, 0x100: 2, 0x1c0: 3, 0x1e0: 4,
		0x280: -1, 0x200: -2, 0x2c0: -3, 0x2e0: -4,
	}
	offWeakStrong = map[int]string{0: "Off", 32: "Weak", 64: "Strong"}
	grainSize     = map[int]string{16: "Small", 32: "Large"}
	whiteBalance  = map[int]string{
		0x000: recipe.WhiteBalanceAuto, 0x001: recipe.WhiteBalanceAutoWhitePriority,
		0x002: recipe.WhiteBalanceAutoAmbience, 0x100: recipe.WhiteBalanceDaylight,
		0x200: recipe.WhiteBalanceShade, 0x300: recipe.WhiteBalanceFluorescent1,
		0x301: recipe.WhiteBalanceFluorescent2, 0x302: recipe.WhiteBalanceFluorescent3,
		0x400: recipe.WhiteBalanceIncandescent, 0x600: recipe.WhiteBalanceUnderwater,
		0xff0: recipe.WhiteBalanceKelvin,
	}
	dRangePriority = map[int]string{1: "Weak", 2: "Strong"}
)

const pictureModeHDR = 0x30

// Decode turns one ExifTool JSON object (exiftool -j -n, with or without
// -G group names) into a Shot. It fails only when the photo has no Fujifilm
// film simulation; settings it can't read stay empty.
func Decode(tags map[string]any) (*Shot, error) {
	t := flatten(tags)
	sh := &Shot{File: str(t["SourceFile"]), Model: str(t["Model"])}
	sh.Sensors = recipe.SensorsIn(sh.Model)

	sat, satOK := num(t["Saturation"])
	if bw, ok := saturationBW[sat]; satOK && ok {
		sh.FilmSimulation = []string{bw}
	} else if fm, ok := num(t["FilmMode"]); ok {
		name, known := filmModes[fm]
		if !known {
			return nil, fmt.Errorf("%s: unknown FilmMode %#x", sh.File, fm)
		}
		sh.FilmSimulation = []string{name}
		if c, ok := saturationColor[sat]; satOK && ok {
			sh.Color = []int{c}
		}
	} else {
		return nil, fmt.Errorf("%s: no Fujifilm film simulation", sh.File)
	}

	if v, ok := num(t["PictureMode"]); ok && v == pictureModeHDR {
		sh.HDR = true
	}
	decodeTone(sh, t)
	decodeEffects(sh, t)
	decodeWB(sh, t)
	decodeDR(sh, t)
	return sh, nil
}

func decodeTone(sh *Shot, t map[string]any) {
	// Highlight and shadow are stored inverted, ×16: −24 is +1.5.
	if v, ok := num(t["HighlightTone"]); ok {
		sh.Highlight = []float64{0 - float64(v)/16} // 0 - x: no "-0"
	}
	if v, ok := num(t["ShadowTone"]); ok {
		sh.Shadow = []float64{0 - float64(v)/16}
	}
	if v, ok := num(t["Sharpness"]); ok {
		if s, known := sharpness[v]; known {
			sh.Sharpness = []int{s}
		}
	}
	if v, ok := num(t["NoiseReduction"]); ok {
		if s, known := noiseReduction[v]; known {
			sh.NoiseReduction = []int{s}
		}
	}
	if v, ok := num(t["Clarity"]); ok {
		sh.Clarity = []int{int(math.Round(float64(v) / 1000))}
	}
	if v, ok := num(t["BWAdjustment"]); ok {
		sh.MonoWarmCool = []int{v}
	}
	if v, ok := num(t["BWMagentaGreen"]); ok {
		sh.MonoMagentaGreen = []int{v}
	}
}

func decodeEffects(sh *Shot, t map[string]any) {
	if v, ok := num(t["GrainEffectRoughness"]); ok {
		if s, known := offWeakStrong[v]; known {
			sh.GrainRoughness = []string{s}
			if s != "Off" {
				if z, ok := num(t["GrainEffectSize"]); ok && grainSize[z] != "" {
					sh.GrainSize = []string{grainSize[z]}
				}
			}
		}
	}
	if v, ok := num(t["ColorChromeEffect"]); ok && offWeakStrong[v] != "" {
		sh.ColorChromeEffect = []string{offWeakStrong[v]}
	}
	if v, ok := num(t["ColorChromeFXBlue"]); ok && offWeakStrong[v] != "" {
		sh.ColorChromeFXBlue = []string{offWeakStrong[v]}
	}
}

func decodeWB(sh *Shot, t map[string]any) {
	v, ok := num(t["WhiteBalance"])
	if !ok {
		return
	}
	mode, known := whiteBalance[v]
	if !known {
		return
	}
	sh.WhiteBalance = []string{mode}
	if mode == recipe.WhiteBalanceKelvin {
		if k, ok := num(t["ColorTemperature"]); ok {
			sh.Kelvin = []int{k}
		}
	}
	// Stored ×20, "red blue": "40 -100" is R+2 B−5.
	if f := strings.Fields(str(t["WhiteBalanceFineTune"])); len(f) == 2 {
		r, err1 := strconv.Atoi(f[0])
		b, err2 := strconv.Atoi(f[1])
		if err1 == nil && err2 == nil {
			sh.WBShiftRed = []int{r / 20}
			sh.WBShiftBlue = []int{b / 20}
		}
	}
}

func decodeDR(sh *Shot, t map[string]any) {
	// On the X-T5, DRangePriority 0 is Auto and 1 is a fixed level, which
	// ExifTool reports as DRangePriorityAuto (1 Weak, 2 Strong). Its tag
	// names look swapped, so the level is read from either tag.
	if p, ok := num(t["DRangePriority"]); ok {
		var s string
		if p == 0 {
			s = "Auto"
		} else if f, ok := num(t["DRangePriorityAuto"]); ok {
			s = dRangePriority[f]
		} else if f, ok := num(t["DRangePriorityFixed"]); ok {
			s = dRangePriority[f]
		}
		if s != "" {
			sh.DRangePriority = []string{s}
			return
		}
	}
	if set, ok := num(t["DynamicRangeSetting"]); ok && set == 0 {
		sh.DynamicRange = []string{"Auto"}
	} else if d, ok := num(t["DevelopmentDynamicRange"]); ok {
		sh.DynamicRange = []string{strconv.Itoa(d)}
	}
	if len(sh.DynamicRange) > 0 {
		sh.DRangePriority = []string{"Off"}
	}
}

// flatten drops ExifTool group names ("FujiFilm:WhiteBalance" →
// "WhiteBalance"). When a tag is in several groups, the FujiFilm one wins:
// EXIF has its own, different WhiteBalance.
func flatten(tags map[string]any) map[string]any {
	out := make(map[string]any, len(tags))
	for k, v := range tags {
		group, name, ok := strings.Cut(k, ":")
		if !ok {
			name = k
		}
		if _, seen := out[name]; seen && (!ok || group != "FujiFilm") {
			continue
		}
		out[name] = v
	}
	return out
}

func num(v any) (int, bool) {
	switch x := v.(type) {
	case float64:
		return int(math.Round(x)), true
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(x))
		return n, err == nil
	}
	return 0, false
}

func str(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case []any:
		parts := make([]string, len(x))
		for i, p := range x {
			parts[i] = fmt.Sprint(p)
		}
		return strings.Join(parts, " ")
	default:
		return fmt.Sprint(x)
	}
}
