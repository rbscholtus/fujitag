package recipe

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Export is one recipe variant to export (fujitag recipes), with the name it
// goes by.
type Export struct {
	Recipe  *Recipe
	Variant *Variant
	// Name is the recipe's name, followed by the variant's sensors when more
	// than one of its variants is exported ("Kodachrome 64 (X-Trans IV)"),
	// and by the article's year when even those are the same.
	Name string
}

// Exports lists the variants of recipes for sensors (all variants if
// sensors is empty; a variant without known sensors only then), in order,
// with a name each.
func Exports(recipes []*Recipe, sensors []string) []Export {
	return exports(recipes, func(r *Recipe) []*Variant {
		var vs []*Variant
		for _, v := range r.Variants {
			if len(sensors) == 0 || slices.ContainsFunc(v.Sensors, func(s string) bool { return slices.Contains(sensors, s) }) {
				vs = append(vs, v)
			}
		}
		return vs
	})
}

// ExportsForXTransV lists the variants of recipes to use on an X-Trans V
// camera (XTransVVariants), in order, with a name each.
func ExportsForXTransV(recipes []*Recipe) []Export {
	return exports(recipes, (*Recipe).XTransVVariants)
}

func exports(recipes []*Recipe, variants func(*Recipe) []*Variant) []Export {
	out := make([]Export, 0, len(recipes))
	for _, r := range recipes {
		vs := variants(r)
		names := variantNames(r.Name, vs)
		for i, v := range vs {
			out = append(out, Export{Recipe: r, Variant: v, Name: names[i]})
		}
	}
	return out
}

// articleYear finds the year in a Fuji X Weekly article URL (/2020/06/18/).
var articleYear = regexp.MustCompile(`/((?:19|20)\d\d)/\d\d/`)

// variantNames names each variant of one recipe so that no two are the same.
func variantNames(name string, vs []*Variant) []string {
	names := make([]string, len(vs))
	if len(vs) == 1 {
		names[0] = name
		return names
	}
	label := func(v *Variant, year bool) string {
		parts := []string{strings.Join(v.Sensors, ", ")}
		if parts[0] == "" {
			parts[0] = "unknown sensor"
		}
		if m := articleYear.FindStringSubmatch(v.URL); year && m != nil {
			parts = append(parts, m[1])
		}
		return strings.Join(parts, ", ")
	}
	count := map[string]int{}
	for _, v := range vs {
		count[label(v, false)]++
	}
	used := map[string]int{}
	for i, v := range vs {
		l := label(v, false)
		if count[l] > 1 {
			l = label(v, true)
		}
		used[l]++
		if used[l] > 1 {
			l = fmt.Sprintf("%s, %d", l, used[l])
		}
		names[i] = name + " (" + l + ")"
	}
	return names
}
