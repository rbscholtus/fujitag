package recipe

import (
	"slices"
	"testing"
)

func TestTableRows(t *testing.T) {
	r := &Recipe{Name: "Test Recipe", Variants: []*Variant{
		{
			Sensors:           []string{"X-Trans V", "X-Trans IV"},
			URL:               "https://example.com/a",
			FilmSimulation:    []string{"Classic Chrome"},
			DynamicRange:      []string{"400"},
			ColorChromeFXBlue: []string{"Weak", "Off"},
			WhiteBalance:      []string{WhiteBalanceKelvin},
			Kelvin:            []int{5900},
			WBShiftRed:        []int{0},
			WBShiftBlue:       []int{-5},
			Highlight:         []float64{-1.5},
			Color:             []int{3},
			ISO:               "Auto, up to ISO 6400",
		},
		{FilmSimulation: []string{"Acros"}, Shadow: []float64{2, 1.5}},
	}}
	header := TableHeader()
	rows := r.TableRows()
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	cell := func(row int, col string) string {
		t.Helper()
		i := slices.Index(header, col)
		if i < 0 {
			t.Fatalf("no column %q", col)
		}
		if len(rows[row]) != len(header) {
			t.Fatalf("row %d has %d cells, header %d", row, len(rows[row]), len(header))
		}
		return rows[row][i]
	}
	for _, c := range []struct {
		row       int
		col, want string
	}{
		{0, "Recipe", "Test Recipe"},
		{0, "Sensors", "X-Trans V, X-Trans IV"},
		{0, "Dynamic Range", "400"},
		{0, "Color Chrome FX Blue", "Weak or Off"},
		{0, "White Balance", "Kelvin"},
		{0, "Kelvin", "5900"},
		{0, "WB Red", "0"},
		{0, "WB Blue", "-5"},
		{0, "Highlight", "-1.5"},
		{0, "Color", "3"},
		{0, "Clarity", ""},
		{0, "ISO", "Auto, up to ISO 6400"},
		{0, "URL", "https://example.com/a"},
		{1, "Recipe", "Test Recipe"},
		{1, "Sensors", ""},
		{1, "Shadow", "2 or 1.5"},
	} {
		if got := cell(c.row, c.col); got != c.want {
			t.Errorf("row %d %s = %q, want %q", c.row, c.col, got, c.want)
		}
	}
}
