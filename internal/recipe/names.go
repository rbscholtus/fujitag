package recipe

import "strings"

// nameKeyReplacer folds typographic quotes, primes and dashes to ASCII.
var nameKeyReplacer = strings.NewReplacer(
	"’", "'", "‘", "'", "‛", "'", "′", "'", "´", "'", "`", "'",
	"“", `"`, "”", `"`, "„", `"`, "″", `"`,
	"–", "-", "—", "-",
)

// NameKey is the form of a recipe name used to compare names: lower case,
// typographic quotes and dashes as ASCII, runs of white space (including
// no-break spaces) as one space, trimmed. "Thommy’s  Ektachrome" and
// "thommy's ektachrome" have the same key. The snippet of the pratik export
// does the same in JavaScript (cmd/fujitag/recipes.go).
func NameKey(name string) string {
	return strings.Join(strings.Fields(strings.ToLower(nameKeyReplacer.Replace(name))), " ")
}
