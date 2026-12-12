package recipe

import (
	"regexp"
	"slices"
	"strings"
)

// cameraSensors maps camera models, as they appear in normalised text (lower
// case, words separated by single spaces), to their sensor generation. Longer
// names come first so "x t30 iii" wins over "x t30".
var cameraSensors = []struct {
	camera, sensor string
}{
	{"x t30 iii", "X-Trans V"}, {"x t30iii", "X-Trans V"},
	{"x t30 ii", "X-Trans IV"}, {"x t30ii", "X-Trans IV"},
	{"x h2s", "X-Trans V"}, {"x h2", "X-Trans V"}, {"x t5", "X-Trans V"}, {"x s20", "X-Trans V"},
	{"x100vi", "X-Trans V"}, {"x t50", "X-Trans V"}, {"x m5", "X-Trans V"}, {"x e5", "X-Trans V"},
	{"x t4", "X-Trans IV"}, {"x pro3", "X-Trans IV"}, {"x100v", "X-Trans IV"}, {"x s10", "X-Trans IV"},
	{"x e4", "X-Trans IV"}, {"x t3", "X-Trans IV"}, {"x t30", "X-Trans IV"},
	{"x t2", "X-Trans III"}, {"x pro2", "X-Trans III"}, {"x h1", "X-Trans III"}, {"x e3", "X-Trans III"},
	{"x t20", "X-Trans III"}, {"x100f", "X-Trans III"},
	{"x t1", "X-Trans II"}, {"x e2", "X-Trans II"}, {"x100t", "X-Trans II"}, {"x pro1", "X-Trans I"},
	{"fifth generation", "X-Trans V"}, {"5th gen", "X-Trans V"},
	{"fourth generation", "X-Trans IV"}, {"4th gen", "X-Trans IV"},
}

var (
	nonWord   = regexp.MustCompile(`[^a-z0-9]+`)
	xtransRE  = regexp.MustCompile(`\bx trans((?: (?:i{1,3}|iv|v|and|amp|or|plus))+)\b`)
	gfxRE     = regexp.MustCompile(`\bgfx\b`)
	romanToXT = map[string]string{"v": "X-Trans V", "iv": "X-Trans IV", "iii": "X-Trans III", "ii": "X-Trans II", "i": "X-Trans I"}
)

// SensorsIn returns the sensor generations a text names, newest first: an
// article title ("Fujifilm X-T5 (X-Trans V)", "X-Trans IV & X-Trans V",
// "for X-Trans IV & V"), a URL slug ("...-x-trans-iv-v-film-simulation-recipe")
// or a listing page URL. Camera models count too ("Fujifilm X100VI" → X-Trans
// V). GFX is reported only when no X-Trans generation is named.
func SensorsIn(text string) []string {
	norm := " " + strings.TrimSpace(nonWord.ReplaceAllString(strings.ToLower(text), " ")) + " "
	found := map[string]bool{}

	for _, m := range xtransRE.FindAllStringSubmatch(norm, -1) {
		for w := range strings.FieldsSeq(m[1]) {
			if s, ok := romanToXT[w]; ok {
				found[s] = true
			}
		}
	}
	rest := norm
	for _, c := range cameraSensors {
		needle := " " + c.camera + " "
		if strings.Contains(rest, needle) {
			found[c.sensor] = true
			rest = strings.ReplaceAll(rest, needle, " ")
		}
	}
	if len(found) == 0 && gfxRE.MatchString(norm) {
		found["GFX"] = true
	}

	var out []string
	for _, s := range Sensors {
		if found[s] {
			out = append(out, s)
		}
	}
	return out
}

// MergeSensors returns the union of sensor lists, newest first.
func MergeSensors(lists ...[]string) []string {
	var out []string
	for _, s := range Sensors {
		for _, l := range lists {
			if slices.Contains(l, s) {
				out = append(out, s)
				break
			}
		}
	}
	return out
}
