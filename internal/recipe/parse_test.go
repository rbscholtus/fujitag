package recipe

import (
	"reflect"
	"strings"
	"testing"
)

// kodakGold is the settings block of Fuji X Weekly's "Kodak Gold 200 —
// Fujifilm X-T5 (X-Trans V)" article, as it reads on the page (2026-12),
// with some article text around it.
const kodakGold = `Kodak introduced Gold in 1986.
Sunny Wall – Phoenix, AZ – Fujifilm X-T5

Film Simulation: Classic Chrome
Grain Effect: Strong, Small
Color Chrome Effect: Weak
Color Chrome FX Blue: Off
White Balance: Daylight, +4 Red & -5 Blue
Dynamic Range: DR400
Highlight: -1.5
Shadow: +0.5
Color: +3
Sharpness: -2
High ISO NR: -4
Clarity: -2
ISO: Auto, up to ISO 6400
Exposure Compensation: +2/3 to +1 (typically)

Example photographs, all camera-made JPEGs.
Clarity: I like to set this to 0 when I'm in a hurry.`

func TestParseKodakGold(t *testing.T) {
	blocks := ParseLines(strings.Split(kodakGold, "\n"))
	if len(blocks) != 1 {
		t.Fatalf("got %d blocks, want 1", len(blocks))
	}
	got := blocks[0].Settings
	want := &Settings{
		FilmSimulation:    []string{"Classic Chrome"},
		DynamicRange:      []string{"400"},
		GrainRoughness:    []string{"Strong"},
		GrainSize:         []string{"Small"},
		ColorChromeEffect: []string{"Weak"},
		ColorChromeFXBlue: []string{"Off"},
		WhiteBalance:      []string{WhiteBalanceDaylight},
		WBShiftRed:        []int{4},
		WBShiftBlue:       []int{-5},
		Highlight:         []float64{-1.5},
		Shadow:            []float64{0.5},
		Color:             []int{3},
		Sharpness:         []int{-2},
		NoiseReduction:    []int{-4},
		Clarity:           []int{-2},
		ISO:               "Auto, up to ISO 6400",
		Exposure:          "+2/3 to +1 (typically)",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("recipe mismatch\n got %+v\nwant %+v", got, want)
	}
}

func TestParseVariants(t *testing.T) {
	tests := []struct {
		line  string
		check func(r *Settings) bool
	}{
		{"Film Simulation: Acros + R", func(r *Settings) bool { return eq(r.FilmSimulation, "Acros+R") }},
		{"Film Simulation: Monochrome (Yellow Filter)", func(r *Settings) bool { return eq(r.FilmSimulation, "Monochrome+Ye") }},
		{"Film Simulation: Provia/STD", func(r *Settings) bool { return eq(r.FilmSimulation, "Provia") }},
		{"Film Simulation: Acros (including +Ye, +R, or +G)", func(r *Settings) bool {
			return eq(r.FilmSimulation, "Acros", "Acros+Ye", "Acros+R", "Acros+G")
		}},
		// Kodak Tri-X 400 (2020): "no faux filter, +Y, +R, or +G".
		{"Film Simulation: Acros ( +Y, +R, +G )", func(r *Settings) bool {
			return eq(r.FilmSimulation, "Acros", "Acros+Ye", "Acros+R", "Acros+G")
		}},
		{"Film Simulation: Acros (Acros+Y, Acros+R, Acros+G)", func(r *Settings) bool {
			return eq(r.FilmSimulation, "Acros", "Acros+Ye", "Acros+R", "Acros+G")
		}},
		{"Film Simulation: Monochrome (+Ye, +R, +G)", func(r *Settings) bool {
			return eq(r.FilmSimulation, "Monochrome", "Monochrome+Ye", "Monochrome+R", "Monochrome+G")
		}},
		{"Film Simulation: Acros (+G)", func(r *Settings) bool { return eq(r.FilmSimulation, "Acros+G") }},
		{"Film Simulation: Acros (STD)", func(r *Settings) bool { return eq(r.FilmSimulation, "Acros") }},
		{"Monochromatic Color (Toning): WC 0 & MG 0 (Off)", func(r *Settings) bool {
			return r.MonoWarmCool[0] == 0 && r.MonoMagentaGreen[0] == 0
		}},
		{"Sharpeness: +1", func(r *Settings) bool { return r.Sharpness[0] == 1 }},
		{"Tone: +6 (warm)", func(r *Settings) bool { return r.MonoWarmCool[0] == 6 }},
		{"B&W Toning: 0", func(r *Settings) bool { return r.MonoWarmCool[0] == 0 }},
		{"Highlight & Shadow: +3", func(r *Settings) bool { return r.Highlight[0] == 3 && r.Shadow[0] == 3 }},
		{"Dynamic Range: N/A", func(r *Settings) bool { return r.DynamicRange == nil && r.DRangePriority == nil }},
		{"Dynamic Range: DR-P Strong", func(r *Settings) bool { return eq(r.DRangePriority, "Strong") }},
		{"Film Simulation: Monochrome+Ye", func(r *Settings) bool { return eq(r.FilmSimulation, "Monochrome+Ye") }},
		{"Film Simulation: PRO Neg. Std", func(r *Settings) bool { return eq(r.FilmSimulation, "Pro Neg. Std") }},
		{"Film Simulation: Nostalgic Neg.", func(r *Settings) bool { return eq(r.FilmSimulation, "Nostalgic Neg.") }},
		{"Film Simulation: Eterna Bleach Bypass", func(r *Settings) bool { return eq(r.FilmSimulation, "Eterna Bleach Bypass") }},
		{"Dynamic Range: DR-Auto", func(r *Settings) bool { return eq(r.DynamicRange, "Auto") }},
		{"Dynamic Range: DR200", func(r *Settings) bool { return eq(r.DynamicRange, "200") }},
		{"Dynamic Range: D-Range Priority Strong", func(r *Settings) bool {
			return r.DynamicRange == nil && eq(r.DRangePriority, "Strong")
		}},
		{"D-Range Priority: Auto", func(r *Settings) bool { return eq(r.DRangePriority, "Auto") }},
		{"Grain Effect: Weak, Large", func(r *Settings) bool {
			return eq(r.GrainRoughness, "Weak") && eq(r.GrainSize, "Large")
		}},
		{"Grain Effect: Off", func(r *Settings) bool { return eq(r.GrainRoughness, "Off") && r.GrainSize == nil }},
		{"Color Chrome FX Blue: Weak (or Off)", func(r *Settings) bool { return eq(r.ColorChromeFXBlue, "Weak", "Off") }},
		{"White Balance: Auto, +2 Red & −4 Blue", func(r *Settings) bool {
			return eq(r.WhiteBalance, WhiteBalanceAuto) && r.WBShiftRed[0] == 2 && r.WBShiftBlue[0] == -4
		}},
		{"White Balance: Auto White Priority, -3 Red & -1 Blue", func(r *Settings) bool {
			return eq(r.WhiteBalance, WhiteBalanceAutoWhitePriority) && r.WBShiftRed[0] == -3 && r.WBShiftBlue[0] == -1
		}},
		{"White Balance: AWB Ambience Priority, +3 Red & -5 Blue", func(r *Settings) bool {
			return eq(r.WhiteBalance, WhiteBalanceAutoAmbience)
		}},
		{"White Balance: Fluorescent 3, -6 Red & -4 Blue", func(r *Settings) bool {
			return eq(r.WhiteBalance, WhiteBalanceFluorescent3) && r.WBShiftRed[0] == -6
		}},
		{"White Balance: 5900K, -1 Red & +4 Blue", func(r *Settings) bool {
			return eq(r.WhiteBalance, WhiteBalanceKelvin) && r.Kelvin[0] == 5900 && r.WBShiftBlue[0] == 4
		}},
		{"White Balance: Shade", func(r *Settings) bool {
			return eq(r.WhiteBalance, WhiteBalanceShade) && r.WBShiftRed[0] == 0 && r.WBShiftBlue[0] == 0
		}},
		{"White Balance: Daylight, R +2 B -4", func(r *Settings) bool {
			return r.WBShiftRed[0] == 2 && r.WBShiftBlue[0] == -4
		}},
		{"Highlight: −1", func(r *Settings) bool { return r.Highlight[0] == -1 }},
		{"Shadow: +2 (or +1.5)", func(r *Settings) bool { return reflect.DeepEqual(r.Shadow, []float64{2, 1.5}) }},
		{"Tone Curve: -1H & +1S", func(r *Settings) bool { return r.Highlight[0] == -1 && r.Shadow[0] == 1 }},
		{"Monochromatic Color: WC +2 & MG -1", func(r *Settings) bool {
			return r.MonoWarmCool[0] == 2 && r.MonoMagentaGreen[0] == -1
		}},
		{"Sharpening: +1", func(r *Settings) bool { return r.Sharpness[0] == 1 }},
		{"Noise Reduction: -4", func(r *Settings) bool { return r.NoiseReduction[0] == -4 }},
	}
	for _, tt := range tests {
		r := &Settings{}
		k, val, _ := splitLabel(normalizeSpace(tt.line))
		if k == keyNone {
			t.Errorf("%q: label not recognised", tt.line)
			continue
		}
		apply(r, k, val, tt.line)
		if len(r.Unparsed) > 0 || !tt.check(r) {
			t.Errorf("%q: got %+v", tt.line, r)
		}
	}
}

func TestParseUnparsed(t *testing.T) {
	r := &Settings{}
	k, val, _ := splitLabel("White Balance: whatever suits the light")
	apply(r, k, val, "White Balance: whatever suits the light")
	if len(r.Unparsed) != 1 {
		t.Errorf("Unparsed = %v, want the line", r.Unparsed)
	}
}

// Older articles put several recipes on one page, each with a heading and a
// bare film simulation line instead of "Film Simulation: ...".
func TestParseMultiRecipePage(t *testing.T) {
	page := `There are seven versions of this recipe.

Fujicolor Pro 160NS Pulled -1

PRO Neg. Hi
Dynamic Range: DR400
Highlight: -2
Shadow: -1
Color: -1
Sharpness: -1
Clarity: -3

Orange Flower – Farmington, UT – Fujifilm X-T30

Fujicolor Pro 160NS Pulled -2

PRO Neg. Hi
Dynamic Range: DR400
Highlight: -2
Shadow: -2
Color: -2
Sharpness: -1
Clarity: -3`
	blocks := ParseLines(strings.Split(page, "\n"))
	if len(blocks) != 2 {
		t.Fatalf("got %d blocks, want 2", len(blocks))
	}
	for i, wantHeading := range []string{"Fujicolor Pro 160NS Pulled -1", "Fujicolor Pro 160NS Pulled -2"} {
		b := blocks[i]
		if b.Heading != wantHeading {
			t.Errorf("block %d heading = %q, want %q", i, b.Heading, wantHeading)
		}
		if !eq(b.Settings.FilmSimulation, "Pro Neg. Hi") {
			t.Errorf("block %d film simulation = %v", i, b.Settings.FilmSimulation)
		}
	}
	if blocks[1].Settings.Shadow[0] != -2 {
		t.Errorf("second block shadow = %v", blocks[1].Settings.Shadow)
	}
}

func TestParseIgnoresStrayLines(t *testing.T) {
	text := "Clarity: I set it to 0.\nColor: the reds are lovely.\nSharpness: -1"
	if blocks := ParseLines(strings.Split(text, "\n")); len(blocks) != 0 {
		t.Errorf("got %d blocks from prose, want 0", len(blocks))
	}
}

func eq(got []string, want ...string) bool {
	return reflect.DeepEqual(got, want)
}

// Excerpt of Fuji X Weekly's "Fujicolor NPS 160 Pulled" article (2021): a
// bare film simulation line and a typo ("Sharpeness") in the middle of the
// settings, which used to end the recipe there.
const npsPulled = `Because it required the Classic Negative film simulation, Color Chrome FX Blue and Clarity, it's only compatible with the Fujifilm X-E4.

Classic Negative

Dynamic Range: DR400

Highlight: -2

Shadow: -2

Color: -4

Noise Reduction: -4

Sharpeness: +1

Clarity: -2

Grain Effect: Weak, Small

Color Chrome Effect: Weak

Color Chrome Effect Blue: Strong

White Balance: Auto, -1 Red & -4 Blue

ISO: Auto, up to ISO 6400

Exposure Compensation: +2/3 to +1 1/3 (typically)

Example photographs, all camera-made JPEGs using this Fujicolor NPS 160 Pulled film simulation recipe:`

func TestParseNPSPulled(t *testing.T) {
	blocks := ParseLines(strings.Split(npsPulled, "\n"))
	if len(blocks) != 1 {
		t.Fatalf("got %d blocks, want 1", len(blocks))
	}
	r := blocks[0].Settings
	if !eq(r.FilmSimulation, "Classic Negative") || r.Sharpness[0] != 1 || r.Clarity[0] != -2 ||
		!eq(r.ColorChromeFXBlue, "Strong") || !eq(r.WhiteBalance, WhiteBalanceAuto) || r.WBShiftBlue[0] != -4 {
		t.Errorf("got %+v", r)
	}
}

// Notes and non-look settings inside a block are skipped silently.
func TestParseIgnoredLabels(t *testing.T) {
	text := "Film Simulation: Classic Chrome\nDynamic Range: DR400\nImage Quality: Normal\nAspect Ratio: 1:1\nHighlight: -1\nShadow: +1\nNote: the WB is Fluorescent 1.\nColor: +2\nUpdate: exposure removed.\nClarity: 0"
	blocks := ParseLines(strings.Split(text, "\n"))
	if len(blocks) != 1 || len(blocks[0].Settings.Unparsed) != 0 || blocks[0].Settings.Clarity == nil {
		t.Errorf("got %+v", blocks)
	}
}

// Unknown "Label: value" lines inside a block are reported, not fatal.
func TestParseUnknownLabelInBlock(t *testing.T) {
	text := "Film Simulation: Classic Chrome\nDynamic Range: DR400\nHighlight: -1\nToe Curve: odd\nShadow: +1\nColor: +2\nClarity: 0"
	blocks := ParseLines(strings.Split(text, "\n"))
	if len(blocks) != 1 {
		t.Fatalf("got %d blocks, want 1", len(blocks))
	}
	r := blocks[0].Settings
	if r.Clarity == nil || len(r.Unparsed) != 1 || r.Unparsed[0] != "Toe Curve: odd" {
		t.Errorf("got %+v", r)
	}
}

// Excerpt of "Kodak Plus-X 125" (2025): Acros with any filter, and a
// "Monochromatic Color (Toning)" label.
func TestParsePlusX(t *testing.T) {
	text := `Film Simulation: Acros (including +Ye, +R, or +G)
Monochromatic Color (Toning): WC 0 & MG 0 (Off)
Dynamic Range: DR200
Grain Effect: Weak, Large
Color Chrome Effect: Strong
Color Chrome FX Blue: Off
White Balance: Daylight, +9 Red & +9 Blue
Highlight: -1
Shadow: +1
Sharpness: -1
High ISO NR: -4
Clarity: +2`
	blocks := ParseLines(strings.Split(text, "\n"))
	if len(blocks) != 1 {
		t.Fatalf("got %d blocks, want 1", len(blocks))
	}
	r := blocks[0].Settings
	if !eq(r.FilmSimulation, "Acros", "Acros+Ye", "Acros+R", "Acros+G") || r.MonoWarmCool[0] != 0 || r.WBShiftBlue[0] != 9 {
		t.Errorf("got %+v", r)
	}
}

// Excerpt of "Getting a Wes Anderson Look ..." (2023): two recipes, each in
// an X-Trans V and an X-Trans IV version, with captions and paragraphs
// between the heading and the settings.
const wesAnderson = `If you are after a Wes Anderson look, check out the four Film Simulation Recipes below!

Vibrant Arizona (X-Trans V)

Look that Way – Buckeye, AZ – Fujifilm X-T5 – Vibrant Arizona Recipe

The Vibrant Arizona Film Simulation Recipe can be characterized as bright, colorful, and warm.

Film Simulation: Classic Chrome
Grain Effect: Weak, Small
Color Chrome Effect: Off
Color Chrome FX Blue: Weak
White Balance: 4350K, +6 Red & -8 Blue
Dynamic Range: DR-P Strong
Color: +4
Sharpness: -2
High ISO NR: -4
Clarity: -3

Example photographs, all camera-made JPEGs using this Vibrant Arizona Film Simulation Recipe on my Fujifilm X-T5:

Backyard Spring – Buckeye, AZ – Fujifilm X-T5

Vibrant Arizona (X-Trans IV)

Red Light – Avondale, AZ – Fujifilm X-E4 – Vibrant Arizona Recipe

Film Simulation: Classic Chrome
Grain Effect: Weak, Small
Color Chrome Effect: Off
Color Chrome FX Blue: Strong
White Balance: 4350K, +6 Red & -8 Blue
Dynamic Range: DR-P Strong
Color: +4
Sharpness: -2
High ISO NR: -4
Clarity: -3

Asteroid City Edit

Cyan

Hue -30

Yellow Pillow – Buckeye, AZ – Fujifilm X-T5 – Indoor Angouleme Recipe

Indoor Angouleme (X-Trans V)

This version of the Indoor Angouleme Film Simulation Recipe uses the new Nostalgic Neg. film simulation.

Film Simulation: Nostalgic Neg.
Grain Effect: Weak, Small
Color Chrome Effect: Strong
Color Chrome FX Blue: Weak
White Balance: Auto Ambience Priority, -2 Red & -6 Blue
Dynamic Range: DR400
Highlight: -2
Shadow: -2
Color: -1
Sharpness: -2
High ISO NR: -4
Clarity: -3`

func TestParseHeadingsAndSensors(t *testing.T) {
	blocks := ParseLines(strings.Split(wesAnderson, "\n"))
	want := []struct{ heading, sensor string }{
		{"Vibrant Arizona", "X-Trans V"},
		{"Vibrant Arizona", "X-Trans IV"},
		{"Indoor Angouleme", "X-Trans V"},
	}
	if len(blocks) != len(want) {
		t.Fatalf("got %d blocks, want %d", len(blocks), len(want))
	}
	for i, w := range want {
		if blocks[i].Heading != w.heading || !reflect.DeepEqual(blocks[i].Sensors, []string{w.sensor}) {
			t.Errorf("block %d: heading %q sensors %v, want %q %q", i, blocks[i].Heading, blocks[i].Sensors, w.heading, w.sensor)
		}
	}
}

// Headings that are camera lists give sensors; the line above names the
// recipe (as on the KodaNeg VC & NC page). Generic headings give no name.
func TestParseCameraListAndGenericHeadings(t *testing.T) {
	block := "Film Simulation: Provia\nDynamic Range: DR400\nHighlight: -1\nShadow: +1\nColor: +2\nClarity: 0\n"
	text := "KodaNeg VC\n\nX-Pro3, X100V, X-T4, X-S10, X-E4, & X-T30 II\n\n" + block +
		"\nExample photographs:\n\nExposure 1\n\n" + block +
		"\nVintage Eterna for the Fujifilm X-H1, X-T3, & X-T30\n\n" + block
	blocks := ParseLines(strings.Split(text, "\n"))
	if len(blocks) != 3 {
		t.Fatalf("got %d blocks", len(blocks))
	}
	want := []struct {
		heading string
		sensors []string
	}{
		{"KodaNeg VC", []string{"X-Trans IV"}},
		{"", nil},
		{"Vintage Eterna", []string{"X-Trans IV", "X-Trans III"}},
	}
	for i, w := range want {
		if blocks[i].Heading != w.heading || !reflect.DeepEqual(blocks[i].Sensors, w.sensors) {
			t.Errorf("block %d: %q %v, want %q %v", i, blocks[i].Heading, blocks[i].Sensors, w.heading, w.sensors)
		}
	}
}

// A setting given per sensor gives settings per sensor (Block.PerSensor),
// in the forms Fuji X Weekly uses.
func TestParsePerSensor(t *testing.T) {
	block := func(line string, replace ...string) Block {
		t.Helper()
		text := strings.Replace(kodakGold, "Color Chrome FX Blue: Off", line, 1)
		for i := 0; i+1 < len(replace); i += 2 {
			text = strings.Replace(text, replace[i], replace[i+1], 1)
		}
		lines := strings.Split(text, "\n")
		bs := ParseLines(lines)
		if len(bs) != 1 {
			t.Fatalf("%s: %d blocks", line, len(bs))
		}
		return bs[0]
	}
	type want struct {
		sensors string
		blue    []string
	}
	for _, tc := range []struct {
		line string
		base []string // FX Blue for sensors no line names
		per  []want
	}{
		{"Color Chrome FX Blue: Strong (X-Trans IV), Weak (X-Trans V)", []string{"Strong", "Weak"},
			[]want{{"X-Trans V", []string{"Weak"}}, {"X-Trans IV", []string{"Strong"}}}},
		{"Color Chrome FX Blue: Off (X-Trans V); Weak (X-Trans IV)", []string{"Off", "Weak"},
			[]want{{"X-Trans V", []string{"Off"}}, {"X-Trans IV", []string{"Weak"}}}},
		// "—" in the article; normalizeSpace makes it " - ".
		{"Color Chrome FX Blue: Strong — Weak for X-Trans V", []string{"Strong"},
			[]want{{"X-Trans V", []string{"Weak"}}}},
		// Camera models in brackets name their sensor; N/A gives no value.
		{"Color Chrome FX Blue: N/A (X-Trans III) or Off (X-T3/X-T30)", []string{"Off"},
			[]want{{"X-Trans IV", []string{"Off"}}, {"X-Trans III", nil}}},
		// Not per sensor: X-Trans IV models without FX Blue, one sensor
		// named, a note in brackets.
		{"Color Chrome FX Blue: Off — N/A for X-T3/X-T30", []string{"Off"}, nil},
		{"Color Chrome FX Blue: Weak (X-Trans IV)", []string{"Weak"}, nil},
		{"Color Chrome FX Blue: Weak (or Off)", []string{"Weak", "Off"}, nil},
	} {
		b := block(tc.line)
		if !reflect.DeepEqual(b.Settings.ColorChromeFXBlue, tc.base) {
			t.Errorf("%s: base FX Blue %v, want %v", tc.line, b.Settings.ColorChromeFXBlue, tc.base)
		}
		var got []want
		for _, ps := range b.PerSensor {
			got = append(got, want{strings.Join(ps.Sensors, ", "), ps.Settings.ColorChromeFXBlue})
			if ps.Settings.Color[0] != 3 || ps.Settings.ISO == "" {
				t.Errorf("%s: other settings lost: %+v", tc.line, ps.Settings)
			}
		}
		if !reflect.DeepEqual(got, tc.per) {
			t.Errorf("%s: per sensor %+v, want %+v", tc.line, got, tc.per)
		}
	}
	// Cameras of one sensor with text after the bracket: not per sensor.
	b := block("Color Chrome FX Blue: Off", "White Balance: Daylight, +4 Red & -5 Blue", "White Balance: Auto White Priority (X100V + X-Pro3: Auto), +4 Red & -7 Blue")
	if b.PerSensor != nil || b.Settings.WBShiftBlue[0] != -7 {
		t.Errorf("white balance with cameras: %+v", b)
	}
	// Two lines per sensor: combined per sensor.
	b = block("Color Chrome FX Blue: Strong (X-Trans IV), Weak (X-Trans V)", "Clarity: -2\n", "Clarity: -2 (X-Trans IV), -3 (X-Trans V)\n")
	if len(b.PerSensor) != 2 || b.PerSensor[0].Settings.Clarity[0] != -3 || b.PerSensor[1].Settings.Clarity[0] != -2 {
		t.Errorf("two lines: %+v", b.PerSensor)
	}
}

func TestNameKey(t *testing.T) {
	for _, s := range []string{"Thommy’s Ektachrome", "thommy's  ektachrome", " Thommy‘s\u00a0Ektachrome ", "THOMMY`S EKTACHROME"} {
		if got := NameKey(s); got != "thommy's ektachrome" {
			t.Errorf("NameKey(%q) = %q", s, got)
		}
	}
	if NameKey("Kodak Gold – 200") != NameKey("kodak gold - 200") || NameKey("“Noir”") != `"noir"` {
		t.Error("dashes or double quotes not folded")
	}
}
