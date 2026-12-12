package tag

import (
	"strconv"
	"strings"

	"github.com/rbscholtus/fujitag/internal/match"
	"github.com/rbscholtus/fujitag/internal/photo"
)

// How settings are written. Change these to abbreviate them (or not).
const (
	// SettingsFieldStyle is for fujitag:Settings. The full form is what
	// Fuji X Weekly articles use, and fujitag can parse it back.
	SettingsFieldStyle = match.FullSettings
	// DescriptionSettingsStyle is for the "Settings:" line in the description.
	DescriptionSettingsStyle = match.ShortSettings
)

// NewOutput is what fujitag records for a photo and its match result: the
// recipe (or film simulation) as title, the settings as description, plus
// what differs for a partial match, and both as keywords.
func NewOutput(res match.Result, sh *photo.Shot, version string) *Output {
	sim := ""
	if len(sh.FilmSimulation) > 0 {
		sim = sh.FilmSimulation[0]
	}
	out := &Output{
		DescLines:    []string{"Settings: " + match.FormatSettings(&sh.Settings, DescriptionSettingsStyle)},
		Keywords:     []string{"Film Sim: " + sim},
		Hierarchical: []string{"Film Sim|" + sim},
		Fujitag: map[string]string{
			"FilmSimulation": sim,
			"Match":          string(res.Kind),
			"Settings":       match.FormatSettings(&sh.Settings, SettingsFieldStyle),
			"Version":        version,
		},
	}
	if res.Kind == match.Partial && len(res.Matches[0].Diffs) > 0 {
		out.DescLines = append(out.DescLines, "Differs: "+strings.Join(res.Matches[0].Diffs, ", "))
	}
	names := make([]string, 0, len(res.Matches))
	var urls []string
	for _, c := range res.Matches {
		names = append(names, c.Recipe.Name)
		out.Keywords = append(out.Keywords, "Recipe: "+c.Recipe.Name)
		out.Hierarchical = append(out.Hierarchical, "Recipe|"+c.Recipe.Name)
		if c.Variant.URL != "" {
			urls = append(urls, c.Variant.URL)
		}
	}
	name := strings.Join(names, " / ")
	out.Title = TitleFor(name, string(res.Kind), sim)
	if len(res.Matches) > 0 {
		best := res.Matches[0]
		out.Fujitag["Recipe"] = name
		out.Fujitag["Variant"] = match.VariantText(best)
		out.Fujitag["Score"] = strconv.FormatFloat(best.Score, 'f', -1, 64)
		out.Fujitag["Differences"] = strings.Join(best.Diffs, "; ")
		out.Fujitag["RecipeURL"] = strings.Join(urls, " ")
	}
	return out
}
