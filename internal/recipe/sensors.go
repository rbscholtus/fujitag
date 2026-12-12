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

// cameraREs match camera models and sensor names in original text, e.g.
// "X-T30 II", "X100VI", "X-Trans IV", "Fifth-Generation". Built from
// cameraSensors, longest first.
var cameraREs = func() []*regexp.Regexp {
	res := make([]*regexp.Regexp, 0, 2+len(cameraSensors))
	res = append(res,
		regexp.MustCompile(`(?i)\bx-?\s?trans\s+(?:iv|v|iii|ii|i)(?:\s*(?:&|and|\+|/|,)\s*(?:iv|v|iii|ii|i)\b)*`),
		regexp.MustCompile(`(?i)\bgfx\s?\w*`),
	)
	for _, c := range cameraSensors {
		parts := strings.Fields(c.camera)
		for i, p := range parts {
			parts[i] = regexp.QuoteMeta(p)
		}
		res = append(res, regexp.MustCompile(`(?i)\b`+strings.Join(parts, `[\s-]?`)+`\b`))
	}
	return res
}()

// fillerRE matches what's left around camera lists once the models are gone:
// "for the Fujifilm", "for", "&", commas, brackets.
var (
	fillerRE   = regexp.MustCompile(`(?i)\bfor\s+(?:the\s+)?(?:fujifilm|fuji)\b|\bfor(?:\s+the)?\s*$|^\s*(?:for|the)\b`)
	leftoverRE = regexp.MustCompile(`[\s,&+/()\-–—:;]+$|^[\s,&+/()\-–—:;]+`)
	emptyParen = regexp.MustCompile(`\(\s*[,&+/\s]*\)`)
	joinersRE  = regexp.MustCompile(`(?i)(?:\s*(?:,|&|\+|\band\b|/)\s*){2,}`)
)

// StripCameras removes camera models, sensor names and the filler around
// them from a heading or name, and returns what's left plus the sensors the
// removed text named. "Vintage Eterna for the Fujifilm X-H1, X-T3, & X-T30"
// gives "Vintage Eterna" and [X-Trans IV, X-Trans III]; a pure camera list
// ("X-Pro3, X100V, X-T4, X-S10, X-E4, & X-T30 II") gives "" and [X-Trans IV].
func StripCameras(s string) (rest string, sensors []string) {
	sensors = SensorsIn(s)
	rest = s
	for _, re := range cameraREs {
		rest = re.ReplaceAllString(rest, " ")
	}
	if rest == s {
		return strings.TrimSpace(s), sensors
	}
	for range 3 {
		rest = emptyParen.ReplaceAllString(rest, " ")
		rest = joinersRE.ReplaceAllString(rest, " ")
		rest = fillerRE.ReplaceAllString(rest, " ")
		rest = leftoverRE.ReplaceAllString(strings.Join(strings.Fields(rest), " "), "")
	}
	return strings.TrimSpace(rest), sensors
}
