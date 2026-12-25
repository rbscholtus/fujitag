package recipe

import "slices"

// Tag is a word for when a recipe suits or how it looks, chosen by the
// user's AI agent (fujitag describe) and shown in pratik's Film Recipes app.
// See docs/decisions.md D25.
type Tag struct {
	Name    string
	Meaning string
}

// Tags is the fixed tag vocabulary, by group: light, subject, look. daylight,
// indoor, night, portrait and vintage are the words of the Film Recipes app's
// filter chips; the others are words its own recipes use, and landscape.
var Tags = []Tag{
	{"daylight", "sunny, bright days"},
	{"overcast", "cloudy, grey or rainy days"},
	{"sunset", "golden hour, late afternoon"},
	{"indoor", "artificial, tungsten or mixed light"},
	{"night", "night, low light, neon"},
	{"portrait", "people, skin tones"},
	{"landscape", "nature, scenery"},
	{"street", "urban, city"},
	{"everyday", "versatile, works in most light"},
	{"warm", "a warm cast"},
	{"cool", "a cool or blue cast"},
	{"vivid", "saturated, punchy colour"},
	{"soft", "muted, pastel, faded or low contrast"},
	{"contrast", "contrasty, dramatic"},
	{"vintage", "nostalgic, old film, expired stock"},
	{"cinematic", "motion-picture film looks"},
}

// MaxTags is the most tags a recipe can have.
const MaxTags = 4

// IsTag reports whether s is in Tags.
func IsTag(s string) bool {
	return slices.ContainsFunc(Tags, func(t Tag) bool { return t.Name == s })
}

// TagNames are the names in Tags, in order.
func TagNames() []string {
	out := make([]string, len(Tags))
	for i, t := range Tags {
		out[i] = t.Name
	}
	return out
}
