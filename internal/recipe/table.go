package recipe

import (
	"strconv"
	"strings"
)

// column is one column of the recipe table: its header and how a variant's
// cell is written.
type column struct {
	header string
	cell   func(name string, v *Variant) string
}

// columns are in the order articles list the settings. Numbers are plain
// ("3", "-1.5") so spreadsheets read them as numbers; a setting the recipe
// doesn't give is empty; alternatives are joined with " or ".
var columns = []column{
	{"Recipe", func(name string, _ *Variant) string { return name }},
	{"Sensors", func(_ string, v *Variant) string { return strings.Join(v.Sensors, ", ") }},
	{"Film Simulation", func(_ string, v *Variant) string { return joinStrings(v.FilmSimulation) }},
	{"Dynamic Range", func(_ string, v *Variant) string { return joinStrings(v.DynamicRange) }},
	{"D-Range Priority", func(_ string, v *Variant) string { return joinStrings(v.DRangePriority) }},
	{"Grain Roughness", func(_ string, v *Variant) string { return joinStrings(v.GrainRoughness) }},
	{"Grain Size", func(_ string, v *Variant) string { return joinStrings(v.GrainSize) }},
	{"Color Chrome Effect", func(_ string, v *Variant) string { return joinStrings(v.ColorChromeEffect) }},
	{"Color Chrome FX Blue", func(_ string, v *Variant) string { return joinStrings(v.ColorChromeFXBlue) }},
	{"White Balance", func(_ string, v *Variant) string { return joinStrings(v.WhiteBalance) }},
	{"Kelvin", func(_ string, v *Variant) string { return joinInts(v.Kelvin) }},
	{"WB Red", func(_ string, v *Variant) string { return joinInts(v.WBShiftRed) }},
	{"WB Blue", func(_ string, v *Variant) string { return joinInts(v.WBShiftBlue) }},
	{"Highlight", func(_ string, v *Variant) string { return joinFloats(v.Highlight) }},
	{"Shadow", func(_ string, v *Variant) string { return joinFloats(v.Shadow) }},
	{"Color", func(_ string, v *Variant) string { return joinInts(v.Color) }},
	{"Sharpness", func(_ string, v *Variant) string { return joinInts(v.Sharpness) }},
	{"High ISO NR", func(_ string, v *Variant) string { return joinInts(v.NoiseReduction) }},
	{"Clarity", func(_ string, v *Variant) string { return joinInts(v.Clarity) }},
	{"Mono Warm/Cool", func(_ string, v *Variant) string { return joinInts(v.MonoWarmCool) }},
	{"Mono Magenta/Green", func(_ string, v *Variant) string { return joinInts(v.MonoMagentaGreen) }},
	{"ISO", func(_ string, v *Variant) string { return v.ISO }},
	{"Exposure Compensation", func(_ string, v *Variant) string { return v.Exposure }},
	{"URL", func(_ string, v *Variant) string { return v.URL }},
}

// TableHeader is the header row of the recipe table (fujitag recipes).
func TableHeader() []string {
	out := make([]string, len(columns))
	for i, c := range columns {
		out[i] = c.header
	}
	return out
}

// TableRows is the recipe as rows of the recipe table, one per variant, in
// the order of TableHeader.
func (r *Recipe) TableRows() [][]string {
	rows := make([][]string, 0, len(r.Variants))
	for _, v := range r.Variants {
		rows = append(rows, TableRow(r.Name, v))
	}
	return rows
}

// TableRow is one variant of the recipe called name as a row of the recipe
// table, in the order of TableHeader.
func TableRow(name string, v *Variant) []string {
	row := make([]string, len(columns))
	for i, c := range columns {
		row[i] = c.cell(name, v)
	}
	return row
}

func joinStrings(v []string) string { return strings.Join(v, " or ") }

func joinInts(v []int) string {
	s := make([]string, len(v))
	for i, n := range v {
		s[i] = strconv.Itoa(n)
	}
	return joinStrings(s)
}

func joinFloats(v []float64) string {
	s := make([]string, len(v))
	for i, f := range v {
		s[i] = strconv.FormatFloat(f, 'f', -1, 64)
	}
	return joinStrings(s)
}
