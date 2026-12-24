package recipe

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// minSettings is how many recognised settings a run of "Key: value" lines
// needs before it counts as a recipe. Articles also contain stray lines such
// as "Clarity: I set it to 0 because ...".
const minSettings = 5

// key identifies a recipe setting.
type key int

const (
	keyNone key = iota
	keyFilmSim
	keyDynamicRange
	keyDRangePriority
	keyGrain
	keyColorChrome
	keyFXBlue
	keyWhiteBalance
	keyToneCurve
	keyHighlight
	keyShadow
	keyHighlightShadow
	keyColor
	keySharpness
	keyNoiseReduction
	keyClarity
	keyMonochromatic
	keyISO
	keyExposure
)

// keyNames maps a normalised label (lower case, letters and digits only) to
// its setting. Fuji X Weekly has used several labels over the years.
var keyNames = map[string]key{
	"filmsimulation":          keyFilmSim,
	"filmsim":                 keyFilmSim,
	"dynamicrange":            keyDynamicRange,
	"dr":                      keyDynamicRange,
	"drangepriority":          keyDRangePriority,
	"dynamicrangepriority":    keyDRangePriority,
	"drp":                     keyDRangePriority,
	"grain":                   keyGrain,
	"graineffect":             keyGrain,
	"colorchromeeffect":       keyColorChrome,
	"colourchromeeffect":      keyColorChrome,
	"colorchrome":             keyColorChrome,
	"colorchromefxblue":       keyFXBlue,
	"colourchromefxblue":      keyFXBlue,
	"colorchromeeffectblue":   keyFXBlue,
	"colorchromeeffectfxblue": keyFXBlue,
	"fxblue":                  keyFXBlue,
	"whitebalance":            keyWhiteBalance,
	"wb":                      keyWhiteBalance,
	"tonecurve":               keyToneCurve,
	"highlight":               keyHighlight,
	"highlights":              keyHighlight,
	"highlighttone":           keyHighlight,
	"shadow":                  keyShadow,
	"shadows":                 keyShadow,
	"shadowtone":              keyShadow,
	"color":                   keyColor,
	"colour":                  keyColor,
	"saturation":              keyColor,
	"sharpness":               keySharpness,
	"sharpening":              keySharpness,
	"sharpeness":              keySharpness,
	"toning":                  keyMonochromatic,
	"tone":                    keyMonochromatic,
	"bwtoning":                keyMonochromatic,
	"highlightshadow":         keyHighlightShadow,
	"highisonr":               keyNoiseReduction,
	"highisonoisereduction":   keyNoiseReduction,
	"noisereduction":          keyNoiseReduction,
	"nr":                      keyNoiseReduction,
	"clarity":                 keyClarity,
	"monochromaticcolor":      keyMonochromatic,
	"monochromaticcolour":     keyMonochromatic,
	"monochromecolor":         keyMonochromatic,
	"iso":                     keyISO,
	"exposurecompensation":    keyExposure,
	"exposure":                keyExposure,
	"exposurecomp":            keyExposure,
}

var (
	labelRE   = regexp.MustCompile(`^\s*([A-Za-z][A-Za-z .\-/&()]{0,40}?)\s*:\s*(.*\S)\s*$`)
	parenRE   = regexp.MustCompile(`\([^)]*\)`)
	numberRE  = regexp.MustCompile(`[+-]?\d+(?:\.\d+)?`)
	orNumRE   = regexp.MustCompile(`(?i)\bor\s+([+-]?\d+(?:\.\d+)?)`)
	redRE     = regexp.MustCompile(`(?i)([+-]?\d+)\s*(?:red|r\b)`)
	blueRE    = regexp.MustCompile(`(?i)([+-]?\d+)\s*(?:blue|b\b)`)
	redPreRE  = regexp.MustCompile(`(?i)\b(?:red|r)\s*([+-]?\d+)`)
	bluePreRE = regexp.MustCompile(`(?i)\b(?:blue|b)\s*([+-]?\d+)`)
	kelvinRE  = regexp.MustCompile(`(?i)(\d{4,5})\s*k\b`)
	drRE      = regexp.MustCompile(`(?i)\b(?:dr\s*-?\s*)?(100|200|400)\b`)
	wcRE      = regexp.MustCompile(`(?i)\b(?:wc|warm(?:\s*/\s*cool)?)\s*([+-]?\d+)`)
	mgRE      = regexp.MustCompile(`(?i)\b(?:mg|magenta(?:\s*/\s*green)?)\s*([+-]?\d+)`)
	toneHRE   = regexp.MustCompile(`(?i)([+-]?\d+(?:\.\d+)?)\s*h\b|\bh(?:ighlights?)?\s*([+-]?\d+(?:\.\d+)?)`)
	toneSRE   = regexp.MustCompile(`(?i)([+-]?\d+(?:\.\d+)?)\s*s\b|\bs(?:hadows?)?\s*([+-]?\d+(?:\.\d+)?)`)
	nonAlnum  = regexp.MustCompile(`[^a-z0-9]+`)
	levelWord = regexp.MustCompile(`(?i)\b(off|weak|strong)\b`)
	sizeWord  = regexp.MustCompile(`(?i)\b(small|large)\b`)
)

// ParseLines finds the recipe blocks in the text lines of an article and
// returns one Block per recipe block, in page order. Names are left empty;
// the caller knows the page title. Each block carries the nearest
// heading-like line above it (for naming recipes on pages with several),
// with camera models and sensor names removed, and the sensors those named.
// A heading that is only a camera list ("X-Pro3, X100V, X-T4, ...") gives
// sensors but no name; the heading above it then gives the name.
func ParseLines(lines []string) []Block {
	var blocks []Block
	var cur *Settings
	var heading, cand, simLine string
	var sensors, candSensors []string

	flush := func() {
		if cur != nil && cur.SettingCount() >= minSettings && len(cur.FilmSimulation) > 0 {
			blocks = append(blocks, Block{Settings: cur, Heading: heading, Sensors: sensors})
		}
		cur = nil
	}

	for _, raw := range lines {
		line := normalizeSpace(raw)
		if line == "" {
			continue
		}
		k, val, labelled := splitLabel(line)
		if k == keyNone {
			switch {
			case labelled && cur != nil:
				// An unknown "Label: value" line inside a block (a typo
				// such as "Sharpeness", or a setting we don't know) is
				// reported, and doesn't end the block. Notes and settings
				// that aren't part of the look are skipped silently.
				if !ignoredLabel(line) {
					cur.Unparsed = append(cur.Unparsed, line)
				}
				continue
			case cur == nil && len(line) <= 40 && len(FilmSimulationsIn(line)) > 0:
				// A bare film simulation name directly above a block
				// ("PRO Neg. Hi" then "Dynamic Range: DR400" ...) is the
				// block's film simulation, as on older multi-recipe pages.
				simLine = line
				continue
			}
			flush()
			simLine = ""
			if isHeadingLike(line) {
				rest, sens := StripCameras(line)
				switch {
				case rest == "" && len(sens) > 0:
					candSensors = sens // a camera list under the name
				default:
					cand, candSensors = rest, sens
				}
			}
			continue
		}
		if cur == nil {
			cur = &Settings{}
			heading, sensors = cand, candSensors
			if isGenericName(heading) {
				heading = ""
			}
			cand, candSensors = "", nil
			if simLine != "" && k != keyFilmSim {
				cur.FilmSimulation = FilmSimulationsIn(simLine)
			}
			simLine = ""
		}
		apply(cur, k, val, line)
	}
	flush()
	return blocks
}

// Block is one recipe found in an article.
type Block struct {
	Settings *Settings
	Heading  string   // nearest heading-like line above the block, cameras removed; "" if none or generic
	Sensors  []string // sensors that heading (or a camera list under it) names; nil if none
}

// genericRE matches headings that aren't recipe names: "Exposure 1",
// "Version 2", "Option B", "Recipe".
var genericRE = regexp.MustCompile(`(?i)^(?:exposure|version|option|variation|variant|part|recipe|settings?|example|alternative)s?\s*(?:#?\s*\w)?$`)

func isGenericName(s string) bool {
	return genericRE.MatchString(strings.TrimSpace(s))
}

// ignoredLabels are "Label: value" lines inside a recipe that aren't part of
// its look: notes, and settings that don't change the rendering.
var ignoredLabels = []string{"note", "notes", "update", "image quality", "aspect ratio", "image size"}

func ignoredLabel(line string) bool {
	label, _, _ := strings.Cut(strings.ToLower(line), ":")
	return slices.Contains(ignoredLabels, strings.TrimSpace(label))
}

// isHeadingLike reports whether a text line could be a recipe heading such as
// "Vibrant Arizona (X-Trans V)": short, not a sentence, not a photo caption
// ("Title – Place – Fujifilm X-T5"), not a credit.
func isHeadingLike(line string) bool {
	if len(line) > 60 || strings.Contains(line, " - ") {
		return false
	}
	if strings.ContainsAny(line[len(line)-1:], ".!?:,;") {
		return false
	}
	low := strings.ToLower(line)
	for _, p := range []string{"photo by", "find this", "find these", "help fuji", "$"} {
		if strings.HasPrefix(low, p) {
			return false
		}
	}
	return true
}

// splitLabel recognises "Key: value" setting lines. labelled is true for any
// "Label: value" line, known or not.
func splitLabel(line string) (k key, val string, labelled bool) {
	m := labelRE.FindStringSubmatch(line)
	if m == nil {
		return keyNone, "", false
	}
	label := parenRE.ReplaceAllString(m[1], "")
	norm := nonAlnum.ReplaceAllString(strings.ToLower(label), "")
	k, ok := keyNames[norm]
	if !ok {
		return keyNone, "", true
	}
	return k, m[2], true
}

// apply parses one setting value into r. Values it can't read are recorded in
// r.Unparsed.
func apply(r *Settings, k key, val, line string) {
	if v := strings.ToLower(strings.TrimSpace(val)); v == "n/a" || v == "na" || v == "none" {
		return // "Dynamic Range: N/A": not specified
	}
	ok := true
	switch k {
	case keyFilmSim:
		r.FilmSimulation = FilmSimulationsIn(val)
		ok = len(r.FilmSimulation) > 0
	case keyDynamicRange:
		r.DynamicRange, r.DRangePriority, ok = parseDynamicRange(val)
	case keyDRangePriority:
		r.DRangePriority = levels(val, "auto")
		ok = len(r.DRangePriority) > 0
	case keyGrain:
		r.GrainRoughness = levels(val, "")
		r.GrainSize = words(sizeWord, val)
		ok = len(r.GrainRoughness) > 0
	case keyColorChrome:
		r.ColorChromeEffect = levels(val, "")
		ok = len(r.ColorChromeEffect) > 0
	case keyFXBlue:
		r.ColorChromeFXBlue = levels(val, "")
		ok = len(r.ColorChromeFXBlue) > 0
	case keyWhiteBalance:
		ok = parseWhiteBalance(r, val)
	case keyToneCurve:
		h, s := firstFloat(toneHRE, val), firstFloat(toneSRE, val)
		if h != nil {
			r.Highlight = []float64{*h}
		}
		if s != nil {
			r.Shadow = []float64{*s}
		}
		ok = h != nil || s != nil
	case keyHighlight:
		r.Highlight, ok = floats(val)
	case keyShadow:
		r.Shadow, ok = floats(val)
	case keyHighlightShadow:
		r.Highlight, ok = floats(val)
		r.Shadow = slices.Clone(r.Highlight)
	case keyColor:
		r.Color, ok = ints(val)
	case keySharpness:
		r.Sharpness, ok = ints(val)
	case keyNoiseReduction:
		r.NoiseReduction, ok = ints(val)
	case keyClarity:
		r.Clarity, ok = ints(val)
	case keyMonochromatic:
		ok = parseMonochromatic(r, val)
	case keyISO:
		r.ISO = val
	case keyExposure:
		r.Exposure = val
	case keyNone:
	}
	if !ok {
		r.Unparsed = append(r.Unparsed, line)
	}
}

// FilmSimulationsIn returns the canonical film simulations named in s, e.g.
// "Classic Chrome", or "Acros+R" for "Acros + Red Filter". Alternatives give
// more than one: "Classic Chrome or Classic Negative", "Provia/STD" (the
// second part isn't a film simulation and is ignored), and "Acros (+Y, +R,
// +G)" or "Acros (including +Ye, +R, or +G)": Acros without a filter or with
// any of them. One filter in brackets, "Monochrome (Yellow Filter)", is that
// filter only.
func FilmSimulationsIn(s string) []string {
	var out []string
	add := func(sim string) {
		if sim != "" && !slices.Contains(out, sim) {
			out = append(out, sim)
		}
	}
	outside, paren, _ := strings.Cut(strings.ToLower(s), "(")
	for part := range strings.SplitSeq(outside, " or ") {
		for alt := range strings.SplitSeq(part, "/") {
			sim := canonicalSim(alt)
			if sim != "Acros" && sim != "Monochrome" || paren == "" {
				add(sim)
				continue
			}
			// B&W filters in brackets: "(Yellow Filter)" names the
			// filter. A list of them, "(+Y, +R, +G)", means "choose the
			// one you want: no faux filter, +Y, +R, or +G" (Fuji X
			// Weekly's answer on Kodak Tri-X 400), as does "(including
			// +Ye, +R, or +G)": Acros alone is a match too.
			var filtered []string
			for _, f := range filterRE.FindAllStringSubmatch(paren, -1) {
				if fs := canonicalSim(sim + " " + f[1] + f[2]); !slices.Contains(filtered, fs) {
					filtered = append(filtered, fs)
				}
			}
			if len(filtered) != 1 || strings.Contains(paren, "including") || strings.Contains(paren, "include") {
				add(sim)
			}
			for _, fs := range filtered {
				add(fs)
			}
		}
	}
	return out
}

// filterRE finds B&W filter names: "+Ye", "+R", "Yellow", "Red Filter".
var filterRE = regexp.MustCompile(`(?i)(?:\+\s*(ye|y|r|g)\b|\b(yellow|red|green)\b)`)

func canonicalSim(s string) string {
	s = strings.ToLower(strings.SplitN(s, "(", 2)[0]) // "Classic Chrome (X-T5)" etc.
	n := nonAlnum.ReplaceAllString(strings.ReplaceAll(s, "+", " plus "), "")
	n = strings.ReplaceAll(n, "filter", "")
	n = strings.ReplaceAll(n, "plus", "")
	for _, base := range []string{"acros", "monochrome"} {
		if rest, ok := strings.CutPrefix(n, base); ok {
			name := map[string]string{"acros": "Acros", "monochrome": "Monochrome"}[base]
			switch rest {
			case "":
				return name
			case "ye", "y", "yellow":
				return name + "+Ye"
			case "r", "red":
				return name + "+R"
			case "g", "green":
				return name + "+G"
			default:
				return ""
			}
		}
	}
	switch n {
	case "provia", "standard", "proviastandard":
		return "Provia"
	case "velvia", "vivid", "velviavivid":
		return "Velvia"
	case "astia", "soft", "astiasoft":
		return "Astia"
	case "classicchrome":
		return "Classic Chrome"
	case "realaace", "reala":
		return "Reala Ace"
	case "proneghi", "pronegativehi", "pronegativehigh", "pronegh":
		return "Pro Neg. Hi"
	case "pronegstd", "pronegativestd", "pronegativestandard", "pronegstandard":
		return "Pro Neg. Std"
	case "classicnegative", "classicneg":
		return "Classic Negative"
	case "nostalgicneg", "nostalgicnegative":
		return "Nostalgic Neg."
	case "eterna", "eternacinema":
		return "Eterna"
	case "eternableachbypass", "bleachbypass":
		return "Eterna Bleach Bypass"
	case "sepia":
		return "Sepia"
	}
	return ""
}

func parseDynamicRange(val string) (dr, drp []string, ok bool) {
	low := strings.ToLower(val)
	if strings.Contains(low, "priority") || strings.Contains(low, "dr-p") || strings.Contains(low, "drp") {
		drp = levels(val, "auto")
		return nil, drp, len(drp) > 0
	}
	for _, m := range drRE.FindAllStringSubmatch(val, -1) {
		if !slices.Contains(dr, m[1]) {
			dr = append(dr, m[1])
		}
	}
	if strings.Contains(low, "auto") {
		dr = append(dr, "Auto")
	}
	return dr, nil, len(dr) > 0
}

func parseWhiteBalance(r *Settings, val string) bool {
	modePart, _, _ := strings.Cut(val, ",")
	low := strings.ToLower(modePart)
	var mode string
	switch {
	case strings.Contains(low, "white priority") || strings.Contains(low, "auto white"):
		mode = WhiteBalanceAutoWhitePriority
	case strings.Contains(low, "ambience") || strings.Contains(low, "ambiance"):
		mode = WhiteBalanceAutoAmbience
	case strings.Contains(low, "auto") || strings.Contains(low, "awb"):
		mode = WhiteBalanceAuto
	case strings.Contains(low, "daylight") || strings.Contains(low, "sunny") || strings.Contains(low, "fine"):
		mode = WhiteBalanceDaylight
	case strings.Contains(low, "shade"):
		mode = WhiteBalanceShade
	case strings.Contains(low, "fluorescent"):
		mode = WhiteBalanceFluorescent1
		if d := numberRE.FindString(low); d == "2" || d == "3" {
			mode = "Fluorescent " + d
		}
	case strings.Contains(low, "incandescent") || strings.Contains(low, "tungsten"):
		mode = WhiteBalanceIncandescent
	case strings.Contains(low, "underwater"):
		mode = WhiteBalanceUnderwater
	}
	if m := kelvinRE.FindStringSubmatch(modePart); m != nil {
		mode = WhiteBalanceKelvin
		k, _ := strconv.Atoi(m[1])
		r.Kelvin = []int{k}
	}
	if mode == "" {
		return false
	}
	r.WhiteBalance = []string{mode}

	shift := val[len(modePart):]
	if red := firstInt(shift, redPreRE, redRE); red != nil {
		r.WBShiftRed = []int{*red}
	}
	if blue := firstInt(shift, bluePreRE, blueRE); blue != nil {
		r.WBShiftBlue = []int{*blue}
	}
	if strings.TrimSpace(shift) == "" {
		// No shift given means 0/0 on Fuji X Weekly.
		r.WBShiftRed, r.WBShiftBlue = []int{0}, []int{0}
	}
	return r.WBShiftRed != nil && r.WBShiftBlue != nil
}

func parseMonochromatic(r *Settings, val string) bool {
	wc, mg := firstInt(val, wcRE), firstInt(val, mgRE)
	if wc == nil && mg == nil {
		// Older cameras have only one (warm/cool) value.
		if n, ok := ints(val); ok {
			r.MonoWarmCool = n
			return true
		}
		return false
	}
	if wc != nil {
		r.MonoWarmCool = []int{*wc}
	}
	if mg != nil {
		r.MonoMagentaGreen = []int{*mg}
	}
	return true
}

// levels returns the Off/Weak/Strong words in s, in order, as alternatives.
// extra adds one more accepted word (e.g. "auto" for D-Range Priority).
func levels(s, extra string) []string {
	out := words(levelWord, s)
	if extra != "" && strings.Contains(strings.ToLower(s), extra) {
		out = append(out, titleCase(extra))
	}
	return out
}

func words(re *regexp.Regexp, s string) []string {
	var out []string
	for _, m := range re.FindAllString(s, -1) {
		w := titleCase(m)
		if !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	return out
}

// floats reads the main value plus any "or X" alternatives.
func floats(s string) ([]float64, bool) {
	first := numberRE.FindString(s)
	if first == "" {
		return nil, false
	}
	vals := []string{first}
	for _, m := range orNumRE.FindAllStringSubmatch(s, -1) {
		vals = append(vals, m[1])
	}
	var out []float64
	for _, v := range vals {
		f, err := strconv.ParseFloat(v, 64)
		if err == nil && !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	return out, len(out) > 0
}

func ints(s string) ([]int, bool) {
	fs, ok := floats(s)
	if !ok {
		return nil, false
	}
	out := make([]int, 0, len(fs))
	for _, f := range fs {
		if f != float64(int(f)) {
			return nil, false
		}
		out = append(out, int(f))
	}
	return out, true
}

func firstInt(s string, res ...*regexp.Regexp) *int {
	for _, re := range res {
		if m := re.FindStringSubmatch(s); m != nil {
			if n, err := strconv.Atoi(m[1]); err == nil {
				return &n
			}
		}
	}
	return nil
}

func firstFloat(re *regexp.Regexp, s string) *float64 {
	m := re.FindStringSubmatch(s)
	if m == nil {
		return nil
	}
	for _, g := range m[1:] {
		if g == "" {
			continue
		}
		if f, err := strconv.ParseFloat(g, 64); err == nil {
			return &f
		}
	}
	return nil
}

func titleCase(s string) string {
	s = strings.ToLower(s)
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// normalizeSpace trims s, folds runs of white space (including no-break
// spaces) to one space, and turns typographic minus signs and dashes in front
// of digits into ASCII '-', so "−1" and "–1" read as -1.
func normalizeSpace(s string) string {
	r := strings.NewReplacer(" ", " ", "−", "-", "–", "-", "—", " - ", " ", " ", " ", " ", "＋", "+")
	s = r.Replace(s)
	return strings.Join(strings.Fields(s), " ")
}
