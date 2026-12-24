package recipe

import "slices"

// adaptedSims are the film simulations whose blue renders deeper on X-Trans V,
// so Fuji X Weekly advises one step less Color Chrome FX Blue when using an
// X-Trans IV recipe on an X-Trans V camera.
var adaptedSims = []string{"Classic Chrome", "Classic Negative", "Eterna", "Eterna Bleach Bypass"}

// AdaptForXTransV returns the X-Trans V version of an X-Trans IV variant of
// r (FX Blue one step lower), or nil when the rule doesn't apply: the recipe
// already has an X-Trans V variant, or the variant doesn't use one of the four
// film simulations or an FX Blue that can be lowered. See docs/matching.md.
func (r *Recipe) AdaptForXTransV(v *Variant) *Variant {
	if !slices.Contains(v.Sensors, "X-Trans IV") || slices.Contains(r.SensorList(), "X-Trans V") || !usesAdaptedSim(v) {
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

// usesAdaptedSim reports whether v uses one of the film simulations whose blue
// renders deeper on X-Trans V.
func usesAdaptedSim(v *Variant) bool {
	return slices.ContainsFunc(v.FilmSimulation, func(s string) bool { return slices.Contains(adaptedSims, s) })
}

// XTransVVariants are the variants of r to use on an X-Trans V camera: its
// X-Trans V variants if it has any (an X-Trans IV variant is then the older
// version), otherwise its X-Trans IV variants that work on X-Trans V as
// published or adapted (AdaptForXTransV). An X-Trans IV variant with one of
// the four film simulations and FX Blue Off or not given can't be adapted
// (FX Blue can't go lower) and is left out, as are older sensors' variants.
func (r *Recipe) XTransVVariants() []*Variant {
	var out []*Variant
	if slices.Contains(r.SensorList(), "X-Trans V") {
		for _, v := range r.Variants {
			if slices.Contains(v.Sensors, "X-Trans V") {
				out = append(out, v)
			}
		}
		return out
	}
	for _, v := range r.Variants {
		if slices.Contains(v.Sensors, "X-Trans IV") && (!usesAdaptedSim(v) || r.AdaptForXTransV(v) != nil) {
			out = append(out, v)
		}
	}
	return out
}
