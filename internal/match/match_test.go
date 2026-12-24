package match

import (
	"slices"
	"strings"
	"testing"

	"github.com/rbscholtus/fujitag/internal/photo"
	"github.com/rbscholtus/fujitag/internal/recipe"
)

// kodakGold is Kodak Gold 200 as published, and as an X-T5 records it.
func kodakGold() recipe.Settings {
	return recipe.Settings{
		FilmSimulation: []string{"Classic Chrome"}, DynamicRange: []string{"400"},
		GrainRoughness: []string{"Strong"}, GrainSize: []string{"Small"},
		ColorChromeEffect: []string{"Weak"}, ColorChromeFXBlue: []string{"Off"},
		WhiteBalance: []string{"Daylight"}, WBShiftRed: []int{4}, WBShiftBlue: []int{-5},
		Highlight: []float64{-1.5}, Shadow: []float64{0.5},
		Color: []int{3}, Sharpness: []int{-2}, NoiseReduction: []int{-4}, Clarity: []int{-2},
	}
}

func shot(edit func(*recipe.Settings)) *photo.Shot {
	s := kodakGold()
	s.DRangePriority = []string{"Off"}
	if edit != nil {
		edit(&s)
	}
	return &photo.Shot{File: "DSCF0001.JPG", Model: "X-T5", Sensors: []string{"X-Trans V"}, Settings: s}
}

func recipes(more ...*recipe.Recipe) []*recipe.Recipe {
	gold := &recipe.Recipe{Name: "Kodak Gold 200", Variants: []*recipe.Variant{
		{Sensors: []string{"X-Trans V"}, Settings: kodakGold()},
	}}
	return append([]*recipe.Recipe{gold}, more...)
}

func TestMatch(t *testing.T) {
	twin := &recipe.Recipe{Name: "Twin", Variants: []*recipe.Variant{{Settings: kodakGold()}}}
	close1 := kodakGold()
	close1.Color = []int{5}
	near := &recipe.Recipe{Name: "Near", Variants: []*recipe.Variant{{Settings: close1}}}
	velvia := kodakGold()
	velvia.FilmSimulation = []string{"Velvia"}
	other := &recipe.Recipe{Name: "Other Sim", Variants: []*recipe.Variant{{Settings: velvia}}}
	sparse := kodakGold()
	sparse.Clarity, sparse.ColorChromeFXBlue, sparse.GrainSize = nil, nil, nil
	old := &recipe.Recipe{Name: "Old", Variants: []*recipe.Variant{{Sensors: []string{"X-Trans III"}, Settings: sparse}}}

	tests := []struct {
		name     string
		recipes  []*recipe.Recipe
		shot     *photo.Shot
		kind     Kind
		desc     string
		noteHave string
	}{
		{"exact", recipes(other), shot(nil), Exact, "Recipe: Kodak Gold 200 (Classic Chrome)", ""},
		{"identical recipes", recipes(twin), shot(nil), Exact, "Recipe: Kodak Gold 200 / Twin (Classic Chrome)", ""},
		{"one step off", recipes(), shot(func(s *recipe.Settings) { s.Sharpness = []int{-1} }), Partial,
			"Recipe: Like Kodak Gold 200 (Classic Chrome)\nDiffers: sharpness -1 (recipe -2)", ""},
		{"half step tone counts 1", recipes(), shot(func(s *recipe.Settings) { s.Highlight = []float64{-1} }), Partial, "", ""},
		{"other WB mode is 2, shift ignored", recipes(), shot(func(s *recipe.Settings) {
			s.WhiteBalance, s.WBShiftRed, s.WBShiftBlue = []string{"Auto"}, []int{0}, []int{0}
		}), Partial, "Recipe: Like Kodak Gold 200 (Classic Chrome)\nDiffers: WB Auto 0R 0B (recipe Daylight +4R -5B)", ""},
		{"WB mode and one more is too far", recipes(), shot(func(s *recipe.Settings) {
			s.WhiteBalance = []string{"Auto"}
			s.Color = []int{2}
		}), None, "Film Sim: Classic Chrome", ""},
		{"not clearly ahead", recipes(near), shot(func(s *recipe.Settings) { s.Color = []int{4} }), None, "", ""},
		{"HDR DR800 is one point", recipes(), shot(func(s *recipe.Settings) { s.DynamicRange = []string{"800"} }), Partial,
			"Recipe: Like Kodak Gold 200 (Classic Chrome)\nDiffers: DR800 (recipe DR400)", ""},
		{"D-Range Priority on, recipe without: one difference", recipes(), shot(func(s *recipe.Settings) {
			s.DRangePriority, s.DynamicRange = []string{"Strong"}, nil
			s.Highlight, s.Shadow = []float64{0}, []float64{0}
		}), Partial, "", ""},
		{"sparse variant is at most partial", []*recipe.Recipe{old}, shot(nil), Partial, "", "doesn't specify"},
		{"film simulation must match", recipes(), shot(func(s *recipe.Settings) { s.FilmSimulation = []string{"Velvia"} }), None,
			"Film Sim: Velvia", "close to Kodak Gold 200 except: film simulation (recipe Classic Chrome)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &Matcher{Recipes: tt.recipes, Config: Default}
			res := m.Match(tt.shot)
			if res.Kind != tt.kind {
				t.Fatalf("kind = %s, want %s (%+v)", res.Kind, tt.kind, res.Matches)
			}
			if got := strings.Join(Description(res, tt.shot), "\n"); tt.desc != "" && got != tt.desc {
				t.Errorf("description = %q\nwant          %q", got, tt.desc)
			}
			if got := Note(res, tt.shot); !strings.Contains(got, tt.noteHave) {
				t.Errorf("note = %q, want it to contain %q", got, tt.noteHave)
			}
		})
	}
}

func TestBestVariantWins(t *testing.T) {
	v4 := kodakGold()
	v4.ColorChromeFXBlue = []string{"Strong"}
	r := &recipe.Recipe{Name: "Two Versions", Variants: []*recipe.Variant{
		{Sensors: []string{"X-Trans IV"}, Settings: v4},
		{Sensors: []string{"X-Trans V"}, Settings: kodakGold()},
	}}
	m := &Matcher{Recipes: []*recipe.Recipe{r}, Config: Default}
	res := m.Match(shot(nil))
	if res.Kind != Exact || res.Matches[0].Variant.Sensors[0] != "X-Trans V" {
		t.Errorf("got %s %+v", res.Kind, res.Matches)
	}
}

func TestSettingsTextRoundTrip(t *testing.T) {
	kelvin := kodakGold()
	kelvin.FilmSimulation = []string{"Classic Negative"}
	kelvin.WhiteBalance, kelvin.Kelvin = []string{"Kelvin"}, []int{5800}
	ambience := kodakGold()
	ambience.WhiteBalance = []string{"Auto Ambience Priority"}
	for _, s := range []recipe.Settings{kodakGold(), kelvin, ambience} {
		sh := &photo.Shot{Settings: s}
		text := SettingsText(&sh.Settings)
		blocks := recipe.ParseLines(strings.Split(text, "; "))
		if len(blocks) != 1 {
			t.Fatalf("%s: %d blocks", text, len(blocks))
		}
		back := &photo.Shot{Settings: *blocks[0].Settings}
		back.ISO, back.Exposure = "", ""
		if got := SettingsText(&back.Settings); got != text {
			t.Errorf("round trip:\n got %s\nwant %s", got, text)
		}
		if len(blocks[0].Settings.Unparsed) > 0 {
			t.Errorf("unparsed: %v", blocks[0].Settings.Unparsed)
		}
	}
	want := "Film Simulation: Classic Chrome; Dynamic Range: DR400; Grain Effect: Strong, Small; Color Chrome Effect: Weak; " +
		"Color Chrome FX Blue: Off; White Balance: Daylight, +4 Red & -5 Blue; Highlight: -1.5; Shadow: +0.5; " +
		"Color: +3; Sharpness: -2; High ISO NR: -4; Clarity: -2"
	s := kodakGold()
	if got := SettingsText(&s); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// SettingsLines with alternatives (the text export) writes every value, the
// way articles do, and recipe.ParseLines reads all of them back.
func TestSettingsLinesAlternatives(t *testing.T) {
	s := recipe.Settings{
		FilmSimulation:    []string{"Acros", "Acros+Ye", "Acros+R", "Acros+G"},
		DynamicRange:      []string{"400", "200"},
		GrainRoughness:    []string{"Strong"},
		GrainSize:         []string{"Large"},
		ColorChromeFXBlue: []string{"Weak", "Off"},
		WhiteBalance:      []string{"Daylight"},
		WBShiftRed:        []int{9},
		WBShiftBlue:       []int{-9},
		Shadow:            []float64{3, 2.5},
		MonoWarmCool:      []int{1}, // no magenta/green, as in older recipes
	}
	lines := SettingsLines(&s, true)
	for _, want := range []string{
		"Film Simulation: Acros (or Acros+Ye, Acros+R, Acros+G)", "Dynamic Range: DR400 (or DR200)",
		"Color Chrome FX Blue: Weak (or Off)", "Shadow: +3 (or +2.5)", "Monochromatic Color: WC +1",
	} {
		if !slices.Contains(lines, want) {
			t.Errorf("no line %q in %q", want, lines)
		}
	}
	blocks := recipe.ParseLines(lines)
	if len(blocks) != 1 {
		t.Fatalf("%d blocks from %q", len(blocks), lines)
	}
	back := blocks[0].Settings
	if !slices.Equal(back.FilmSimulation, s.FilmSimulation) || !slices.Equal(back.DynamicRange, s.DynamicRange) ||
		!slices.Equal(back.ColorChromeFXBlue, s.ColorChromeFXBlue) || !slices.Equal(back.Shadow, s.Shadow) ||
		!slices.Equal(back.MonoWarmCool, s.MonoWarmCool) || len(back.Unparsed) > 0 {
		t.Errorf("read back as %+v", back)
	}
	if got, want := SettingsText(&s), strings.Join(SettingsLines(&s, false), "; "); got != want || strings.Contains(got, "(or") {
		t.Errorf("SettingsText %q: want first values only", got)
	}
}

func TestXTransVAdaptation(t *testing.T) {
	nps := kodakGold()
	nps.FilmSimulation = []string{"Classic Negative"}
	nps.ColorChromeFXBlue = []string{"Strong"}
	iv := &recipe.Recipe{Name: "NPS", Variants: []*recipe.Variant{{Sensors: []string{"X-Trans IV"}, Settings: nps}}}
	provia := nps
	provia.FilmSimulation = []string{"Provia"}
	ivProvia := &recipe.Recipe{Name: "Provia IV", Variants: []*recipe.Variant{{Sensors: []string{"X-Trans IV"}, Settings: provia}}}
	withV := &recipe.Recipe{Name: "Has V", Variants: []*recipe.Variant{
		{Sensors: []string{"X-Trans IV"}, Settings: nps},
		{Sensors: []string{"X-Trans V"}, Settings: func() recipe.Settings { s := nps; s.ColorChromeFXBlue = []string{"Off"}; return s }()},
	}}

	shotWith := func(sim, blue, sensor string) *photo.Shot {
		sh := shot(func(s *recipe.Settings) { s.FilmSimulation = []string{sim}; s.ColorChromeFXBlue = []string{blue} })
		sh.Sensors = []string{sensor}
		return sh
	}
	tests := []struct {
		name    string
		r       *recipe.Recipe
		shot    *photo.Shot
		kind    Kind
		adapted bool
	}{
		{"X-T5 with FX Blue one lower: exact, adapted", iv, shotWith("Classic Negative", "Weak", "X-Trans V"), Exact, true},
		{"X-T5 with the recipe as published: exact", iv, shotWith("Classic Negative", "Strong", "X-Trans V"), Exact, false},
		{"X-T4 with FX Blue one lower: partial", iv, shotWith("Classic Negative", "Weak", "X-Trans IV"), Partial, false},
		{"Provia isn't adapted", ivProvia, shotWith("Provia", "Weak", "X-Trans V"), Partial, false},
		{"recipe with its own X-Trans V variant isn't adapted", withV, shotWith("Classic Negative", "Weak", "X-Trans V"), Partial, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &Matcher{Recipes: []*recipe.Recipe{tt.r}, Config: Default}
			res := m.Match(tt.shot)
			if res.Kind != tt.kind {
				t.Fatalf("kind = %s, want %s", res.Kind, tt.kind)
			}
			if got := res.Matches[0].Adapted; got != tt.adapted {
				t.Errorf("adapted = %v, want %v", got, tt.adapted)
			}
			if tt.adapted && VariantText(res.Matches[0]) != "X-Trans IV, adapted for X-Trans V" {
				t.Errorf("variant text = %q", VariantText(res.Matches[0]))
			}
		})
	}
}

func TestShortSettingsText(t *testing.T) {
	s := kodakGold()
	want := "DR400 · H -1.5 S +0.5 · Color +3 · Sharp -2 · NR -4 · Clarity -2 · " +
		"Grain Strong Small · CCE Weak · FX Blue Off · WB Daylight +4R -5B"
	if got := FormatSettings(&s, ShortSettings); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestDRangePriorityDiff(t *testing.T) {
	m := &Matcher{Recipes: recipes(), Config: Default}
	sh := shot(func(s *recipe.Settings) {
		s.DRangePriority, s.DynamicRange = []string{"Strong"}, nil
		s.Highlight, s.Shadow = []float64{0}, []float64{0}
	})
	res := m.Match(sh)
	if res.Kind != Partial || res.Matches[0].Score != 1 ||
		!slices.Equal(res.Matches[0].Diffs, []string{"D-Range Priority Strong (recipe off: DR400, H -1.5 S +0.5)"}) {
		t.Errorf("got %s %v", res.Kind, res.Matches)
	}
}
