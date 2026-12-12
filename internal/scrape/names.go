package scrape

import (
	"regexp"
	"strings"

	"github.com/rbscholtus/fujitag/internal/recipe"
)

var (
	// "Kodak Gold 200 — Fujifilm X-T5 (X-Trans V) Film Simulation Recipe"
	nameSuffixRE = regexp.MustCompile(`(?i)\s*(?:[—–|:]|\s-)\s*(?:a\s+|my\s+|new\s+)*(?:fujifilm|fuji|x-trans|x100|gfx).*$`)
	// "Fujifilm X-Trans IV (...) Film Simulation Recipe: Fujicolor NPS 160 Pulled"
	namePrefixRE = regexp.MustCompile(`(?i)^.*\bfilm\s+simulation\s+recipes?\s*:\s*`)
	// "... Film Simulation Recipe" left at the end.
	nameTailRE = regexp.MustCompile(`(?i)\s*(?:film\s+simulation\s+)?recipes?\s*$`)
	quotesRE   = regexp.MustCompile("^[\"'“”‘’]+|[\"'“”‘’]+$")
)

// CleanName turns an article title into a recipe name, e.g.
// "Kodak Gold 200 — Fujifilm X-T5 (X-Trans V) Film Simulation Recipe" →
// "Kodak Gold 200". Titles it can't shorten are returned unchanged.
func CleanName(title string) string {
	t := strings.TrimSpace(collapse(title))
	if loc := namePrefixRE.FindStringIndex(t); loc != nil && loc[1] < len(t) {
		t = t[loc[1]:]
	}
	if loc := nameSuffixRE.FindStringIndex(t); loc != nil && loc[0] > 0 {
		t = t[:loc[0]]
	}
	if s := nameTailRE.ReplaceAllString(t, ""); s != "" {
		t = s
	}
	t = strings.TrimSpace(quotesRE.ReplaceAllString(strings.TrimSpace(t), ""))
	if rest, _ := recipe.StripCameras(t); rest != "" {
		t = rest // "Pushed CineStill 800T (X100V + X-Pro3)" → "Pushed CineStill 800T"
	}
	if t == "" {
		return strings.TrimSpace(title)
	}
	return t
}
