// Package match finds the recipe a photo was taken with, by comparing the
// photo's settings with every recipe variant. See docs/matching.md.
package match

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/rbscholtus/fujitag/internal/photo"
	"github.com/rbscholtus/fujitag/internal/recipe"
)

// Kind is the kind of result.
type Kind string

// Result kinds.
const (
	Exact   Kind = "exact"
	Partial Kind = "partial"
	None    Kind = "none"
)

// Config holds the threshold and weights. The defaults are in Default.
type Config struct {
	Threshold float64 // highest score of a partial match
	Gap       float64 // how far the next best recipe must be behind for a partial match

	WBMode     float64 // white balance mode differs
	WBAutoMode float64 // Auto vs Auto White Priority vs Auto Ambience Priority
	NR         float64 // noise reduction differs
}

// Default is the configuration described in docs/matching.md.
var Default = Config{Threshold: 2, Gap: 1, WBMode: 2, WBAutoMode: 1, NR: 0.5}

// Candidate is one recipe compared with the photo, using its best variant.
type Candidate struct {
	Recipe  *recipe.Recipe
	Variant *recipe.Variant
	Score   float64
	Diffs   []string // what differs, e.g. "DR 800 (recipe 400)"
	Sparse  bool     // the variant doesn't specify settings the photo has
	Sensor  bool     // the variant is for the photo's sensor
	// Adapted: an X-Trans IV variant matched with FX Blue one step lower,
	// as advised for X-Trans V cameras.
	Adapted bool
}

// Result is the outcome for one photo.
type Result struct {
	Kind    Kind
	Matches []Candidate // the recipe, or several with identical settings; empty for None
	// NearMiss is a recipe whose settings all match except the film
	// simulation, e.g. a C slot used with another film simulation. Never
	// written to the photo; only for reviewing a dry run.
	NearMiss *Candidate
}

// Matcher compares photos with a set of recipes.
type Matcher struct {
	Recipes []*recipe.Recipe
	Config  Config
}

// Match finds the recipe for one photo.
func (m *Matcher) Match(sh *photo.Shot) Result {
	var cands []Candidate
	for _, r := range m.Recipes {
		if c, ok := m.best(r, sh, false); ok {
			cands = append(cands, c)
		}
	}
	slices.SortStableFunc(cands, func(a, b Candidate) int {
		if a.Score != b.Score {
			return cmpFloat(a.Score, b.Score)
		}
		return boolFirst(a.Sensor, b.Sensor)
	})

	res := Result{Kind: None}
	switch {
	case len(cands) > 0 && cands[0].Score == 0 && !cands[0].Sparse:
		res.Kind = Exact
		for _, c := range cands {
			if c.Score == 0 && !c.Sparse {
				res.Matches = append(res.Matches, c)
			}
		}
	case len(cands) > 0 && cands[0].Score <= m.Config.Threshold &&
		(len(cands) == 1 || cands[1].Score-cands[0].Score >= m.Config.Gap):
		res.Kind = Partial
		res.Matches = cands[:1]
	}
	if res.Kind == None {
		res.NearMiss = m.nearMiss(sh)
	}
	return res
}

// nearMiss finds the recipe that would be a match if the film simulation
// were ignored: the closest one within the partial-match threshold.
func (m *Matcher) nearMiss(sh *photo.Shot) *Candidate {
	var best *Candidate
	for _, r := range m.Recipes {
		c, ok := m.best(r, sh, true)
		if ok && c.Score <= m.Config.Threshold && (best == nil || better(c, *best)) {
			best = &c
		}
	}
	return best
}

// best returns the recipe's best variant for the photo; false when no
// variant has the photo's film simulation.
func (m *Matcher) best(r *recipe.Recipe, sh *photo.Shot, anySim bool) (Candidate, bool) {
	var best Candidate
	found := false
	for _, v := range r.Variants {
		if !anySim && !slices.Contains(v.FilmSimulation, first(sh.FilmSimulation)) {
			continue
		}
		if anySim && slices.Contains(v.FilmSimulation, first(sh.FilmSimulation)) {
			continue
		}
		c := m.compare(sh, v)
		c.Recipe = r
		c.Sensor = overlaps(v.Sensors, sh.Sensors)
		if !found || better(c, best) {
			best, found = c, true
		}
		if av := adaptForXTransV(r, v, sh); av != nil {
			c := m.compare(sh, av)
			c.Recipe, c.Variant, c.Adapted = r, v, true
			if better(c, best) {
				best = c
			}
		}
	}
	return best, found
}

// adaptedSims are the film simulations whose blue renders deeper on X-Trans V,
// so Fuji X Weekly advises one step less Color Chrome FX Blue when using an
// X-Trans IV recipe on an X-Trans V camera.
var adaptedSims = []string{"Classic Chrome", "Classic Negative", "Eterna", "Eterna Bleach Bypass"}

// adaptForXTransV returns the X-Trans V version of an X-Trans IV variant
// (FX Blue one step lower), or nil when the rule doesn't apply: the photo
// isn't from an X-Trans V camera, the recipe already has an X-Trans V
// variant, or the variant doesn't use one of the four film simulations or
// an FX Blue that can be lowered.
func adaptForXTransV(r *recipe.Recipe, v *recipe.Variant, sh *photo.Shot) *recipe.Variant {
	if !slices.Contains(sh.Sensors, "X-Trans V") || !slices.Contains(v.Sensors, "X-Trans IV") ||
		slices.Contains(r.SensorList(), "X-Trans V") ||
		!slices.ContainsFunc(v.FilmSimulation, func(s string) bool { return slices.Contains(adaptedSims, s) }) {
		return nil
	}
	lower := map[string]string{"Strong": "Weak", "Weak": "Off"}
	var blue []string
	for _, b := range v.ColorChromeFXBlue {
		if l, ok := lower[b]; ok && !slices.Contains(blue, l) {
			blue = append(blue, l)
		}
	}
	if len(blue) == 0 {
		return nil
	}
	av := *v
	av.ColorChromeFXBlue = blue
	return &av
}

func better(a, b Candidate) bool {
	if a.Score != b.Score {
		return a.Score < b.Score
	}
	if a.Sparse != b.Sparse {
		return !a.Sparse
	}
	return a.Sensor && !b.Sensor
}

// compare scores one variant against the photo.
func (m *Matcher) compare(sh *photo.Shot, v *recipe.Variant) Candidate {
	c := Candidate{Variant: v}
	add := func(points float64, diff string) {
		if points > 0 {
			c.Score += points
			c.Diffs = append(c.Diffs, diff)
		}
	}
	// gap notes a setting the photo has but the variant doesn't specify.
	gap := func(photoHas, recipeHas bool) bool {
		if photoHas && !recipeHas {
			c.Sparse = true
		}
		return photoHas && recipeHas
	}
	s := &v.Settings

	// D-Range Priority replaces DR, highlight and shadow: the camera then
	// records no DR and tones of 0. When only one side uses it, that's one
	// difference (one setting changed), and DR and tones aren't compared.
	photoDRP := len(sh.DRangePriority) > 0 && sh.DRangePriority[0] != "Off"
	recipeDRP := len(s.DRangePriority) > 0 && !slices.Contains(s.DRangePriority, "Off")
	compareTones := false
	switch {
	case photoDRP && recipeDRP:
		add(category(sh.DRangePriority, s.DRangePriority), fmt.Sprintf("D-Range Priority %s (recipe %s)", sh.DRangePriority[0], alts(s.DRangePriority, id)))
	case photoDRP:
		add(1, fmt.Sprintf("D-Range Priority %s (recipe off: %s)", sh.DRangePriority[0], recipeDRText(s)))
	case recipeDRP:
		add(1, fmt.Sprintf("D-Range Priority off (recipe %s)", alts(s.DRangePriority, id)))
	default:
		compareTones = true
		if gap(len(sh.DynamicRange) > 0, len(s.DynamicRange) > 0) {
			add(category(sh.DynamicRange, s.DynamicRange), fmt.Sprintf("%s (recipe %s)", drText(sh.DynamicRange[0]), alts(s.DynamicRange, drText)))
		}
	}
	cat := func(name string, got, want []string) {
		if gap(len(got) > 0, len(want) > 0) {
			add(category(got, want), fmt.Sprintf("%s %s (recipe %s)", name, got[0], alts(want, id)))
		}
	}
	cat("grain", sh.GrainRoughness, s.GrainRoughness)
	if first(sh.GrainRoughness) != "Off" && !slices.Equal(s.GrainRoughness, []string{"Off"}) {
		cat("grain size", sh.GrainSize, s.GrainSize)
	}
	cat("Color Chrome", sh.ColorChromeEffect, s.ColorChromeEffect)
	cat("FX Blue", sh.ColorChromeFXBlue, s.ColorChromeFXBlue)

	m.compareWB(sh, s, gap, add)

	steps := func(name string, got, want []int) {
		if gap(len(got) > 0, len(want) > 0) {
			add(intSteps(got[0], want), fmt.Sprintf("%s %s (recipe %s)", name, signed(got[0]), alts(want, signed)))
		}
	}
	tone := func(name string, got, want []float64) {
		if gap(len(got) > 0, len(want) > 0) {
			add(halfSteps(got[0], want), fmt.Sprintf("%s %s (recipe %s)", name, signedF(got[0]), alts(want, signedF)))
		}
	}
	if compareTones {
		tone("highlight", sh.Highlight, s.Highlight)
		tone("shadow", sh.Shadow, s.Shadow)
	}
	steps("color", sh.Color, s.Color)
	steps("sharpness", sh.Sharpness, s.Sharpness)
	steps("clarity", sh.Clarity, s.Clarity)
	if len(sh.NoiseReduction) > 0 && len(s.NoiseReduction) > 0 && !slices.Contains(s.NoiseReduction, sh.NoiseReduction[0]) {
		add(m.Config.NR, fmt.Sprintf("NR %s (recipe %s)", signed(sh.NoiseReduction[0]), alts(s.NoiseReduction, signed)))
	}
	if len(s.MonoWarmCool) > 0 && len(sh.MonoWarmCool) > 0 {
		steps("warm/cool", sh.MonoWarmCool, s.MonoWarmCool)
	}
	if len(s.MonoMagentaGreen) > 0 && len(sh.MonoMagentaGreen) > 0 {
		steps("magenta/green", sh.MonoMagentaGreen, s.MonoMagentaGreen)
	}
	return c
}

func (m *Matcher) compareWB(sh *photo.Shot, s *recipe.Settings, gap func(bool, bool) bool, add func(float64, string)) {
	if !gap(len(sh.WhiteBalance) > 0, len(s.WhiteBalance) > 0) {
		return
	}
	mode := sh.WhiteBalance[0]
	if !slices.Contains(s.WhiteBalance, mode) {
		// Another WB mode brings its own shift, so the shift isn't compared.
		points := m.Config.WBMode
		if isAuto(mode) && slices.ContainsFunc(s.WhiteBalance, isAuto) {
			points = m.Config.WBAutoMode
		}
		add(points, fmt.Sprintf("WB %s (recipe %s)", wbText(sh.Settings), wbText(*s)))
		return
	}
	pts := 0.0
	if mode == recipe.WhiteBalanceKelvin && len(sh.Kelvin) > 0 && len(s.Kelvin) > 0 && !slices.Contains(s.Kelvin, sh.Kelvin[0]) {
		pts++
	}
	if len(sh.WBShiftRed) > 0 {
		if len(s.WBShiftRed) > 0 {
			pts += intSteps(sh.WBShiftRed[0], s.WBShiftRed)
		}
		if len(s.WBShiftBlue) > 0 {
			pts += intSteps(sh.WBShiftBlue[0], s.WBShiftBlue)
		}
	}
	add(pts, fmt.Sprintf("WB %s (recipe %s)", wbText(sh.Settings), wbText(*s)))
}

// recipeDRText is a recipe's DR and tones, e.g. "DR400, H -1.5 S +0.5".
func recipeDRText(s *recipe.Settings) string {
	var parts []string
	if len(s.DynamicRange) > 0 {
		parts = append(parts, alts(s.DynamicRange, drText))
	}
	var tone []string
	if len(s.Highlight) > 0 {
		tone = append(tone, "H "+alts(s.Highlight, signedF))
	}
	if len(s.Shadow) > 0 {
		tone = append(tone, "S "+alts(s.Shadow, signedF))
	}
	if len(tone) > 0 {
		parts = append(parts, strings.Join(tone, " "))
	}
	return strings.Join(parts, ", ")
}

func isAuto(mode string) bool {
	return mode == recipe.WhiteBalanceAuto || mode == recipe.WhiteBalanceAutoWhitePriority || mode == recipe.WhiteBalanceAutoAmbience
}

func category(got, want []string) float64 {
	if slices.Contains(want, got[0]) {
		return 0
	}
	return 1
}

func intSteps(got int, want []int) float64 {
	best := math.Inf(1)
	for _, w := range want {
		best = min(best, math.Abs(float64(got-w)))
	}
	return best
}

func halfSteps(got float64, want []float64) float64 {
	best := math.Inf(1)
	for _, w := range want {
		best = min(best, math.Abs(got-w)*2)
	}
	return best
}

func overlaps(a, b []string) bool {
	return slices.ContainsFunc(a, func(s string) bool { return slices.Contains(b, s) })
}

func first(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

func cmpFloat(a, b float64) int {
	if a < b {
		return -1
	}
	return 1
}

func boolFirst(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return -1
	default:
		return 1
	}
}

func alts[T any](vals []T, f func(T) string) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = f(v)
	}
	return strings.Join(parts, " or ")
}

func id(s string) string { return s }

func signed(n int) string {
	if n > 0 {
		return fmt.Sprintf("+%d", n)
	}
	return fmt.Sprint(n)
}

func signedF(f float64) string {
	if f > 0 {
		return fmt.Sprintf("+%g", f)
	}
	return fmt.Sprintf("%g", f)
}

func drText(s string) string {
	if s == "Auto" {
		return s
	}
	return "DR" + s
}
