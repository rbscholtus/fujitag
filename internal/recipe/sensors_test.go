package recipe

import (
	"reflect"
	"testing"
)

func TestSensorsIn(t *testing.T) {
	v, iv, iii := "X-Trans V", "X-Trans IV", "X-Trans III"
	tests := []struct {
		in   string
		want []string
	}{
		{"Kodak Gold 200 — Fujifilm X-T5 (X-Trans V) Film Simulation Recipe", []string{v}},
		{"PRO Negative 160C — Fujifilm X100VI Film Simulation Recipe", []string{v}},
		{"Expired ECN-2 100T — Fujifilm X-Trans IV & X-Trans V Film Simulation Recipe", []string{v, iv}},
		{"https://fujixweekly.com/2026/01/13/bewaremyvelvia-a-fujifilm-film-simulation-recipe-for-x-trans-iv-v/", []string{v, iv}},
		{"Kodak T-Max P3200 — A Fujifilm Film Simulation Recipe for X-Trans IV & V", []string{v, iv}},
		{"Fujifilm X-Trans IV (X-Pro3, X100V, X-T4, X-S10 & X-E4) Film Simulation Recipe: Fujicolor NPS 160 Pulled", []string{iv}},
		{"Nostalgic Emulsion — Fujifilm X-Trans III (plus X-T3 & X-T30) Film Simulation Recipe", []string{iv, iii}},
		{"Classic Retro — a Fujifilm Recipe for Fifth-Generation Cameras", []string{v}},
		{"Pushed Analog — Fujifilm X-T50 (X-Trans V) Film Simulation Recipe", []string{v}},
		{"https://fujixweekly.com/fujifilm-x-trans-iv-recipes/", []string{iv}},
		{"https://fujixweekly.com/fujifilm-x-trans-v-recipes/", []string{v}},
		{"Vivid Chrome — a Fujifilm Recipe for X and GFX Cameras", []string{"GFX"}},
		{"Atlantic Sunrise — A Fujifilm Film Simulation Recipe", nil},
		{"X-T30 III owners can use this too", []string{v}},
	}
	for _, tt := range tests {
		if got := SensorsIn(tt.in); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("SensorsIn(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestStripCameras(t *testing.T) {
	v, iv, iii := "X-Trans V", "X-Trans IV", "X-Trans III"
	tests := []struct {
		in, rest string
		sensors  []string
	}{
		{"Vintage Eterna for the Fujifilm X-H1, X-T3, & X-T30", "Vintage Eterna", []string{iv, iii}},
		{"Vintage Eterna for Fujifilm X-Trans V", "Vintage Eterna", []string{v}},
		{"X-Pro3, X100V, X-T4, X-S10, X-E4, & X-T30 II", "", []string{iv}},
		{"(X-T4, X-S10, X-E4, & X-T30 II)", "", []string{iv}},
		{"Pushed CineStill 800T (X100V + X-Pro3)", "Pushed CineStill 800T", []string{iv}},
		{"Vibrant Arizona (X-Trans IV)", "Vibrant Arizona", []string{iv}},
		{"Kodak Gold 200", "Kodak Gold 200", nil},
		{"Fujifilm Negative (X-T5)", "Fujifilm Negative", []string{v}},
		{"Fujicolor Pro 160NS Pulled -1", "Fujicolor Pro 160NS Pulled -1", nil},
	}
	for _, tt := range tests {
		rest, sensors := StripCameras(tt.in)
		if rest != tt.rest || !reflect.DeepEqual(sensors, tt.sensors) {
			t.Errorf("StripCameras(%q) = %q, %v; want %q, %v", tt.in, rest, sensors, tt.rest, tt.sensors)
		}
	}
}
