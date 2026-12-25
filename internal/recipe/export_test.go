package recipe

import (
	"slices"
	"strings"
	"testing"
)

func TestExportsNamesAndSensors(t *testing.T) {
	recipes := []*Recipe{
		{Name: "Kodachrome 64", Variants: []*Variant{
			{Sensors: []string{"X-Trans V"}, URL: "https://fujixweekly.com/2022/11/28/a/"},
			{Sensors: []string{"X-Trans IV"}, URL: "https://fujixweekly.com/2020/02/18/b/"},
			{Sensors: []string{"X-Trans IV"}, URL: "https://fujixweekly.com/2019/03/04/c/"},
			{Sensors: []string{"X-Trans III"}, URL: "https://fujixweekly.com/2018/01/01/d/"},
		}},
		{Name: "Solo", Variants: []*Variant{{Sensors: []string{"X-Trans IV", "X-Trans III"}}}},
		{Name: "Unknown", Variants: []*Variant{{}}},
	}
	names := func(es []Export) []string {
		out := make([]string, 0, len(es))
		for _, e := range es {
			out = append(out, e.Name)
		}
		return out
	}
	got := names(Exports(recipes, []string{"X-Trans V", "X-Trans IV"}))
	want := []string{"Kodachrome 64 (X-Trans V)", "Kodachrome 64 (X-Trans IV, 2020)", "Kodachrome 64 (X-Trans IV, 2019)", "Solo"}
	if !slices.Equal(got, want) {
		t.Errorf("V and IV: %q, want %q", got, want)
	}
	if got := names(Exports(recipes, nil)); len(got) != 6 || got[3] != "Kodachrome 64 (X-Trans III)" || got[5] != "Unknown" {
		t.Errorf("all: %q", got)
	}
	// The same sensors and year twice: numbered.
	same := []*Variant{{Sensors: []string{"X-Trans IV"}}, {Sensors: []string{"X-Trans IV"}}}
	if got := variantNames("R", same); got[0] == got[1] {
		t.Errorf("names not unique: %q", got)
	}
}

func TestPratik(t *testing.T) {
	v := &Variant{Sensors: []string{"X-Trans V"}, URL: "https://fujixweekly.com/2023/10/24/kodak-gold-200/",
		FilmSimulation: []string{"Classic Chrome"}, DynamicRange: []string{"400"},
		GrainRoughness: []string{"Strong"}, ColorChromeEffect: []string{"Weak"}, ColorChromeFXBlue: []string{"Off", "Weak"},
		WhiteBalance: []string{WhiteBalanceDaylight}, WBShiftRed: []int{4}, WBShiftBlue: []int{-5},
		Highlight: []float64{-1.5}, Shadow: []float64{0.5}, Color: []int{3}, Sharpness: []int{-2},
		NoiseReduction: []int{-4}, Clarity: []int{-2}, ISO: "Auto, up to ISO 6400", Exposure: "+2/3 to +1",
	}
	r := &Recipe{Name: "Kodak Gold 200", Variants: []*Variant{v}}
	p, err := Export{Recipe: r, Variant: v, Name: r.Name}.Pratik()
	if err != nil {
		t.Fatal(err)
	}
	want := PratikRecipe{
		ID: "fujitag-kodak-gold-200", Name: "Kodak Gold 200", Tags: []string{"color", "fujitag"},
		Site: "Fuji X Weekly", URL: v.URL, Film: "classic-chrome", Grain: "strong-small",
		ColorChrome: "weak", ColorChromeBlue: "off", SmoothSkin: "off", WB: "daylight", Kelvin: 5500,
		WBRed: 4, WBBlue: -5, DR: "400", Highlight: -1.5, Shadow: 0.5, Color: 3, Sharpness: -2, NR: -4, Clarity: -2,
		ISO: v.ISO, Exposure: v.Exposure,
	}
	desc := p.Description
	p.Description = ""
	if !slices.Equal(p.Tags, want.Tags) {
		t.Errorf("tags %v", p.Tags)
	}
	p.Tags = want.Tags
	if p.Film != want.Film || p.Grain != want.Grain || p.WB != want.WB || p.DR != want.DR || p.ID != want.ID ||
		p.Highlight != want.Highlight || p.ColorChromeBlue != want.ColorChromeBlue || p.Site != want.Site || p.Kelvin != want.Kelvin {
		t.Errorf("got  %+v\nwant %+v", p, want)
	}
	if !strings.Contains(desc, "Color Chrome FX Blue Off or Weak") {
		t.Errorf("description doesn't name the alternatives: %q", desc)
	}
}

// Every film simulation and white balance fujitag knows has an id in the
// app, so no recipe is left out for that.
func TestPratikMapsEverything(t *testing.T) {
	for _, f := range FilmSimulations {
		if pratikFilms[f] == "" {
			t.Errorf("film simulation %q has no pratik id", f)
		}
	}
	for _, wb := range []string{WhiteBalanceAuto, WhiteBalanceAutoWhitePriority, WhiteBalanceAutoAmbience, WhiteBalanceDaylight,
		WhiteBalanceShade, WhiteBalanceFluorescent1, WhiteBalanceFluorescent2, WhiteBalanceFluorescent3,
		WhiteBalanceIncandescent, WhiteBalanceUnderwater, WhiteBalanceKelvin} {
		if pratikWB[wb] == "" {
			t.Errorf("white balance %q has no pratik id", wb)
		}
	}
}

func TestPratikCases(t *testing.T) {
	export := func(r *Recipe) PratikRecipe {
		t.Helper()
		p, err := Export{Recipe: r, Variant: r.Variants[0], Name: r.Name}.Pratik()
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	// An X-Trans IV Classic Negative recipe without an X-Trans V version:
	// FX Blue one step lower, and the description says so.
	iv := &Recipe{Name: "NPS", Variants: []*Variant{{Sensors: []string{"X-Trans IV"},
		FilmSimulation: []string{"Classic Negative"}, ColorChromeFXBlue: []string{"Strong"},
	}}}
	if p := export(iv); p.ColorChromeBlue != "weak" || !strings.Contains(p.Description, "adapted for X-Trans V") {
		t.Errorf("adapted: %+v", p)
	}
	// Kelvin, DR Auto, a mono film with only warm/cool, D-Range Priority.
	k := &Recipe{Name: "K", Variants: []*Variant{{
		FilmSimulation: []string{"Acros", "Acros+R"}, WhiteBalance: []string{WhiteBalanceKelvin}, Kelvin: []int{6300},
		DynamicRange: []string{"Auto"}, GrainRoughness: []string{"Weak"}, GrainSize: []string{"Large"},
		MonoWarmCool: []int{-2}, DRangePriority: []string{"Strong"},
	}}}
	p := export(k)
	if p.Film != "acros" || p.WB != "kelvin" || p.Kelvin != 6300 || p.DR != "auto" || p.Grain != "weak-large" ||
		p.MonoWC != -2 || p.Tags[0] != "bw" || !strings.Contains(p.Description, "D-Range Priority Strong") {
		t.Errorf("cases: %+v", p)
	}
	unknown := &Recipe{Name: "U", Variants: []*Variant{{FilmSimulation: []string{"Ektachrome"}}}}
	if _, err := (Export{Recipe: unknown, Variant: unknown.Variants[0], Name: "U"}).Pratik(); err == nil {
		t.Error("want an error for an unknown film simulation")
	}
	if got := slug("Kodak Portra 400 v2 (X-Trans IV, 2020)"); got != "kodak-portra-400-v2-x-trans-iv-2020" {
		t.Errorf("slug %q", got)
	}
}

// On X-Trans V: a recipe's X-Trans V variants if it has any; otherwise its
// X-Trans IV variants that work as published or adapted.
func TestXTransVVariants(t *testing.T) {
	iv := func(film string, blue ...string) *Variant {
		return &Variant{Sensors: []string{"X-Trans IV"}, FilmSimulation: []string{film}, ColorChromeFXBlue: blue}
	}
	v5 := &Variant{Sensors: []string{"X-Trans V"}, FilmSimulation: []string{"Classic Chrome"}}
	old := &Variant{Sensors: []string{"X-Trans III"}, FilmSimulation: []string{"Provia"}}
	for _, tc := range []struct {
		name string
		vs   []*Variant
		want int // variants kept
	}{
		{"has X-Trans V: IV is the older version", []*Variant{v5, iv("Provia")}, 1},
		{"IV works as published", []*Variant{iv("Velvia"), old}, 1},
		{"IV adapted", []*Variant{iv("Classic Chrome", "Weak")}, 1},
		{"IV with FX Blue Off can't be adapted", []*Variant{iv("Classic Negative", "Off")}, 0},
		{"IV without FX Blue (X-T30) can't be adapted", []*Variant{iv("Eterna")}, 0},
		{"two IV versions", []*Variant{iv("Acros"), iv("Eterna Bleach Bypass", "Strong")}, 2},
	} {
		r := &Recipe{Name: "R", Variants: tc.vs}
		if got := r.XTransVVariants(); len(got) != tc.want {
			t.Errorf("%s: %d variants, want %d", tc.name, len(got), tc.want)
		}
	}
	recipes := []*Recipe{
		{Name: "Both", Variants: []*Variant{v5, iv("Provia")}},
		{Name: "Off", Variants: []*Variant{iv("Classic Chrome", "Off")}},
		{Name: "Velvia", Variants: []*Variant{iv("Velvia")}},
	}
	es := ExportsForXTransV(recipes)
	if len(es) != 2 || es[0].Name != "Both" || es[1].Name != "Velvia" {
		t.Errorf("exports: %+v", es)
	}
	p, err := es[1].Pratik()
	if err != nil || !strings.Contains(p.Description, "works on X-Trans V as published") {
		t.Errorf("description %q, err %v", p.Description, err)
	}
}

// A described recipe: the author, and the description followed only by the
// notes that matter when using it.
func TestPratikDescribed(t *testing.T) {
	v := &Variant{Sensors: []string{"X-Trans IV"}, Author: "Ann", Description: "Soft and warm",
		FilmSimulation: []string{"Classic Negative"}, ColorChromeFXBlue: []string{"Strong"}, DRangePriority: []string{"Weak"},
		DynamicRange: []string{"200", "400"}}
	r := &Recipe{Name: "NPS", Variants: []*Variant{v}}
	p, err := Export{Recipe: r, Variant: v, Name: r.Name}.Pratik()
	want := "Soft and warm. Adapted for X-Trans V: Color Chrome FX Blue one step lower. " +
		"Set D-Range Priority Weak on the camera by hand. The recipe allows: Dynamic Range 200 or 400."
	if err != nil || p.By != "Ann" || p.Description != want {
		t.Errorf("by %q, description %q, err %v", p.By, p.Description, err)
	}
	v.FilmSimulation, v.DRangePriority, v.DynamicRange = []string{"Velvia"}, nil, nil
	if p, err := (Export{Recipe: r, Variant: v, Name: r.Name}).Pratik(); err != nil || p.Description != v.Description+"." {
		t.Errorf("without notes: %q, err %v", p.Description, err)
	}
}

// Mood tags come right after color/bw, so the app's cards show them;
// "fujitag" goes last.
func TestPratikTags(t *testing.T) {
	v := &Variant{Tags: []string{"warm", "daylight"}}
	v.FilmSimulation = []string{"Classic Chrome"}
	r := &Recipe{Name: "R", Variants: []*Variant{v}}
	p, err := Export{Recipe: r, Variant: v, Name: "R"}.Pratik()
	if err != nil || !slices.Equal(p.Tags, []string{"color", "warm", "daylight", "fujitag"}) {
		t.Errorf("tags %q, err %v", p.Tags, err)
	}
	v.FilmSimulation, v.Tags = []string{"Acros"}, nil
	if p, _ := (Export{Recipe: r, Variant: v, Name: "R"}).Pratik(); !slices.Equal(p.Tags, []string{"bw", "fujitag"}) {
		t.Errorf("untagged: %q", p.Tags)
	}
}

func TestTagVocabulary(t *testing.T) {
	// The words of the Film Recipes app's filter chips.
	for _, chip := range []string{"daylight", "indoor", "night", "portrait", "vintage"} {
		if !IsTag(chip) {
			t.Errorf("chip %q not in Tags", chip)
		}
	}
	if len(TagNames()) != 16 || IsTag("Warm") || IsTag("bw") {
		t.Errorf("tags: %q", TagNames())
	}
}
