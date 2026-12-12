package photo

import (
	"slices"
	"testing"
)

// Tags from real X-T5 files (exiftool -j -n -G1), one per recipe in use.
func TestDecode(t *testing.T) {
	// Kodak Gold 200: Classic Chrome, Color +3, DR400, H −1.5, S +0.5, ...
	kodakGold := map[string]any{
		"SourceFile": "DSCF0001.JPG", "IFD0:Model": "X-T5",
		"FujiFilm:FilmMode": 1536.0, "FujiFilm:Saturation": 192.0,
		"FujiFilm:HighlightTone": 24.0, "FujiFilm:ShadowTone": -8.0,
		"FujiFilm:Sharpness": 2.0, "FujiFilm:NoiseReduction": 736.0, "FujiFilm:Clarity": -2000.0,
		"FujiFilm:GrainEffectRoughness": 64.0, "FujiFilm:GrainEffectSize": 16.0,
		"FujiFilm:ColorChromeEffect": 32.0, "FujiFilm:ColorChromeFXBlue": 0.0,
		"FujiFilm:WhiteBalance": 256.0, "ExifIFD:WhiteBalance": 0.0,
		"FujiFilm:WhiteBalanceFineTune": "80 -100",
		"FujiFilm:DynamicRangeSetting":  1.0, "FujiFilm:DevelopmentDynamicRange": 400.0,
		"FujiFilm:PictureMode": 256.0,
	}
	sh, err := Decode(kodakGold)
	if err != nil {
		t.Fatal(err)
	}
	checks := []struct {
		name      string
		got, want any
	}{
		{"film", sh.FilmSimulation, []string{"Classic Chrome"}},
		{"color", sh.Color, []int{3}},
		{"highlight", sh.Highlight, []float64{-1.5}},
		{"shadow", sh.Shadow, []float64{0.5}},
		{"sharpness", sh.Sharpness, []int{-2}},
		{"nr", sh.NoiseReduction, []int{-4}},
		{"clarity", sh.Clarity, []int{-2}},
		{"grain", sh.GrainRoughness, []string{"Strong"}},
		{"grain size", sh.GrainSize, []string{"Small"}},
		{"cce", sh.ColorChromeEffect, []string{"Weak"}},
		{"fx blue", sh.ColorChromeFXBlue, []string{"Off"}},
		{"wb", sh.WhiteBalance, []string{"Daylight"}},
		{"red", sh.WBShiftRed, []int{4}},
		{"blue", sh.WBShiftBlue, []int{-5}},
		{"dr", sh.DynamicRange, []string{"400"}},
		{"sensors", sh.Sensors, []string{"X-Trans V"}},
	}
	for _, c := range checks {
		if !equal(c.got, c.want) {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
	if sh.HDR {
		t.Error("HDR set")
	}
}

func TestDecodeSpecialCases(t *testing.T) {
	tests := []struct {
		name  string
		tags  map[string]any
		check func(*Shot) bool
	}{
		{"kelvin", map[string]any{"FilmMode": 2048.0, "WhiteBalance": 4080.0, "ColorTemperature": 5800.0, "WhiteBalanceFineTune": "20 -60"},
			func(s *Shot) bool {
				return s.WhiteBalance[0] == "Kelvin" && s.Kelvin[0] == 5800 && s.WBShiftRed[0] == 1
			}},
		{"fluorescent 3", map[string]any{"FilmMode": 1792.0, "WhiteBalance": 770.0},
			func(s *Shot) bool { return s.WhiteBalance[0] == "Fluorescent 3" }},
		{"auto ambience", map[string]any{"FilmMode": 2304.0, "WhiteBalance": 2.0, "Saturation": 1024.0},
			func(s *Shot) bool { return s.WhiteBalance[0] == "Auto Ambience Priority" && s.Color[0] == -2 }},
		{"dr auto", map[string]any{"FilmMode": 1536.0, "DynamicRangeSetting": 0.0, "DevelopmentDynamicRange": 200.0},
			func(s *Shot) bool { return s.DynamicRange[0] == "Auto" }},
		{"hdr", map[string]any{"FilmMode": 2816.0, "PictureMode": 48.0, "DynamicRangeSetting": 1.0, "DevelopmentDynamicRange": 800.0},
			func(s *Shot) bool { return s.HDR && s.DynamicRange[0] == "800" }},
		// From X-T5 files, shot in menu order.
		{"acros", map[string]any{"Saturation": 1280.0, "BWAdjustment": 0.0, "BWMagentaGreen": 0.0},
			func(s *Shot) bool {
				return s.FilmSimulation[0] == "Acros" && len(s.Color) == 0 && s.MonoWarmCool[0] == 0
			}},
		{"acros ye", map[string]any{"Saturation": 1282.0}, func(s *Shot) bool { return s.FilmSimulation[0] == "Acros+Ye" }},
		{"acros r", map[string]any{"Saturation": 1281.0}, func(s *Shot) bool { return s.FilmSimulation[0] == "Acros+R" }},
		{"acros g", map[string]any{"Saturation": 1283.0}, func(s *Shot) bool { return s.FilmSimulation[0] == "Acros+G" }},
		{"monochrome", map[string]any{"Saturation": 768.0}, func(s *Shot) bool { return s.FilmSimulation[0] == "Monochrome" }},
		{"monochrome ye", map[string]any{"Saturation": 770.0}, func(s *Shot) bool { return s.FilmSimulation[0] == "Monochrome+Ye" }},
		{"monochrome r", map[string]any{"Saturation": 769.0}, func(s *Shot) bool { return s.FilmSimulation[0] == "Monochrome+R" }},
		{"monochrome g", map[string]any{"Saturation": 771.0}, func(s *Shot) bool { return s.FilmSimulation[0] == "Monochrome+G" }},
		{"sepia", map[string]any{"Saturation": 784.0}, func(s *Shot) bool { return s.FilmSimulation[0] == "Sepia" }},
		// D-Range Priority Weak, Strong, Auto on an X-T5.
		{"drp weak", map[string]any{"FilmMode": 0.0, "DRangePriority": 1.0, "DRangePriorityAuto": 1.0},
			func(s *Shot) bool { return s.DRangePriority[0] == "Weak" && len(s.DynamicRange) == 0 }},
		{"drp strong", map[string]any{"FilmMode": 0.0, "DRangePriority": 1.0, "DRangePriorityAuto": 2.0},
			func(s *Shot) bool { return s.DRangePriority[0] == "Strong" }},
		{"drp auto", map[string]any{"FilmMode": 0.0, "DRangePriority": 0.0, "DRangePriorityFixed": 1.0},
			func(s *Shot) bool { return s.DRangePriority[0] == "Auto" }},
		{"color -4, sharpness +1", map[string]any{"FilmMode": 512.0, "Saturation": 1248.0, "Sharpness": 132.0, "HighlightTone": 32.0},
			func(s *Shot) bool { return s.Color[0] == -4 && s.Sharpness[0] == 1 && s.Highlight[0] == -2 }},
		{"grain off has no size", map[string]any{"FilmMode": 0.0, "GrainEffectRoughness": 0.0, "GrainEffectSize": 0.0},
			func(s *Shot) bool { return s.GrainRoughness[0] == "Off" && len(s.GrainSize) == 0 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sh, err := Decode(tt.tags)
			if err != nil {
				t.Fatal(err)
			}
			if !tt.check(sh) {
				t.Errorf("got %+v", sh.Settings)
			}
		})
	}
}

func TestDecodeNotFuji(t *testing.T) {
	if _, err := Decode(map[string]any{"SourceFile": "IMG_1.JPG", "Model": "iPhone"}); err == nil {
		t.Error("want error for a photo without film simulation")
	}
}

func equal(a, b any) bool {
	switch x := a.(type) {
	case []string:
		y, ok := b.([]string)
		return ok && slices.Equal(x, y)
	case []int:
		y, ok := b.([]int)
		return ok && slices.Equal(x, y)
	case []float64:
		y, ok := b.([]float64)
		return ok && slices.Equal(x, y)
	}
	return false
}
