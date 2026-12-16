// Package tag works out what fujitag writes into a photo or sidecar, and
// what it removes, without ever touching metadata the user wrote. It only
// adds or replaces fujitag's own, recognisable parts: one description line
// (plus an optional settings line), a title it wrote itself, prefixed
// keywords and the fujitag: XMP fields. See docs/requirements.md R4–R11.
package tag

import (
	_ "embed"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/rbscholtus/fujitag/internal/recipe"
)

// Config is the ExifTool config that defines the fujitag XMP namespace.
//
//go:embed fujitag.config
var Config []byte

// Field names for Options.Fields.
const (
	FieldDescription = "description"
	FieldTitle       = "title"
	FieldKeywords    = "keywords"
)

// FujitagFields are the fujitag: XMP fields, in the order they are written.
var FujitagFields = []string{
	"FilmSimulation", "Recipe", "Variant", "Match", "Score",
	"Differences", "RecipeURL", "Settings", versionField,
}

// versionField records the fujitag version that last changed the file.
const versionField = "Version"

// Kind is the kind of file a target is.
type Kind int

// Target kinds.
const (
	JPEG    Kind = iota // embedded, with IPTC as well as XMP
	HEIF                // embedded, XMP only
	Sidecar             // an .xmp file
)

// Fields are the current values of the fields fujitag cares about in one
// file or sidecar.
type Fields struct {
	Description  string // XMP-dc:Description
	Caption      string // IPTC:Caption-Abstract
	Title        string // XMP-dc:Title
	ObjectName   string // IPTC:ObjectName
	Subject      []string
	Keywords     []string // IPTC:Keywords
	Hierarchical []string // XMP-lr:HierarchicalSubject
	Fujitag      map[string]string
}

// ReadTags are the ExifTool tags (with group names) that Fields are read from.
var ReadTags = []string{
	"XMP-dc:Description", "IPTC:Caption-Abstract", "XMP-dc:Title", "IPTC:ObjectName",
	"XMP-dc:Subject", "IPTC:Keywords", "XMP-lr:HierarchicalSubject", "XMP-fujitag:all",
	"XMP:all", // to know whether a sidecar has anything else in it
}

// ReadFields picks the Fields out of one ExifTool JSON object (-j -G1).
func ReadFields(obj map[string]any) Fields {
	f := Fields{
		Description:  str(obj["XMP-dc:Description"]),
		Caption:      str(obj["IPTC:Caption-Abstract"]),
		Title:        str(obj["XMP-dc:Title"]),
		ObjectName:   str(obj["IPTC:ObjectName"]),
		Subject:      list(obj["XMP-dc:Subject"]),
		Keywords:     list(obj["IPTC:Keywords"]),
		Hierarchical: list(obj["XMP-lr:HierarchicalSubject"]),
		Fujitag:      map[string]string{},
	}
	for k, v := range obj {
		if name, ok := strings.CutPrefix(k, "XMP-fujitag:"); ok {
			f.Fujitag[name] = str(v)
		}
	}
	return f
}

// Output is what fujitag wants recorded for one photo.
type Output struct {
	DescLines    []string // "Recipe: <settings>", and "Differs: …" for a partial match
	Title        string
	Keywords     []string // "Recipe: Kodak Gold 200", "Film Sim: Classic Chrome"
	Hierarchical []string // "Recipe|Kodak Gold 200", "Film Sim|Classic Chrome"
	Fujitag      map[string]string
}

// Options say which fields to write.
type Options struct {
	Fields  []string // FieldDescription, FieldTitle, FieldKeywords
	Fujitag bool     // write the fujitag: fields
	Force   bool     // overwrite a title fujitag didn't write
	Cleanup bool     // remove fujitag's parts from fields not chosen
}

// Change is one ExifTool tag assignment: "-XMP-dc:Title=value". An empty
// Value deletes the tag; List assignments replace the whole list.
type Change struct {
	Tag    string
	Values []string // one value, or the items of a list; none deletes
	List   bool
}

// Plan works out the changes for one target. want is nil to only remove
// fujitag's parts (a place fujitag isn't writing to). Notes explain anything
// left alone, e.g. a title the user wrote.
func Plan(kind Kind, cur Fields, want *Output, opt Options) (changes []Change, notes []string) {
	chosen := func(f string) bool { return want != nil && slices.Contains(opt.Fields, f) }
	touch := func(f string) bool { return chosen(f) || opt.Cleanup || want == nil }
	set := func(tag, old, val string) {
		if old != val {
			changes = append(changes, Change{Tag: tag, Values: nonEmpty(val)})
		}
	}

	// Description: one merged text, written to XMP and (JPEG) IPTC.
	if touch(FieldDescription) {
		var ours []string
		if chosen(FieldDescription) {
			ours = want.DescLines
		}
		if chosen(FieldDescription) {
			base := cur.Description
			if base == "" {
				base = cur.Caption
			}
			text := MergeLines(base, ours)
			set("XMP-dc:Description", cur.Description, text)
			if kind == JPEG {
				set("IPTC:Caption-Abstract", cur.Caption, text)
			}
		} else {
			set("XMP-dc:Description", cur.Description, MergeLines(cur.Description, nil))
			if kind == JPEG {
				set("IPTC:Caption-Abstract", cur.Caption, MergeLines(cur.Caption, nil))
			}
		}
	}

	// Title: only fujitag's own, unless forced.
	if touch(FieldTitle) {
		titles := []struct{ tag, old string }{{"XMP-dc:Title", cur.Title}}
		if kind == JPEG {
			titles = append(titles, struct{ tag, old string }{"IPTC:ObjectName", cur.ObjectName})
		}
		for _, t := range titles {
			ours := t.old == "" || IsOwnTitle(t.old, cur.Fujitag)
			switch {
			case chosen(FieldTitle) && (ours || opt.Force):
				set(t.tag, t.old, want.Title)
			case chosen(FieldTitle):
				notes = append(notes, "title kept: "+t.old)
			case t.old != "" && IsOwnTitle(t.old, cur.Fujitag):
				set(t.tag, t.old, "")
			}
		}
	}

	// Keywords: replace fujitag's prefixed ones, keep the rest.
	if touch(FieldKeywords) {
		var add, addH []string
		if chosen(FieldKeywords) {
			add, addH = want.Keywords, want.Hierarchical
		}
		lists := []struct {
			tag  string
			old  []string
			add  []string
			ours func(string) bool
		}{
			{"XMP-dc:Subject", cur.Subject, add, IsOwnKeyword},
			{"XMP-lr:HierarchicalSubject", cur.Hierarchical, addH, isOwnHierarchical},
		}
		if kind == JPEG {
			lists = append(lists, struct {
				tag  string
				old  []string
				add  []string
				ours func(string) bool
			}{"IPTC:Keywords", cur.Keywords, add, IsOwnKeyword})
		}
		for _, l := range lists {
			next := slices.DeleteFunc(slices.Clone(l.old), l.ours)
			next = append(next, l.add...)
			if !slices.Equal(next, l.old) {
				changes = append(changes, Change{Tag: l.tag, Values: next, List: true})
			}
		}
	}

	// fujitag: fields.
	switch {
	case want != nil && opt.Fujitag:
		for _, k := range FujitagFields {
			if k != versionField {
				set("XMP-fujitag:"+k, cur.Fujitag[k], want.Fujitag[k])
			}
		}
		// A new fujitag version alone is no reason to rewrite the file.
		if len(changes) > 0 || cur.Fujitag[versionField] == "" {
			set("XMP-fujitag:"+versionField, cur.Fujitag[versionField], want.Fujitag[versionField])
		}
	case len(cur.Fujitag) > 0 && (opt.Cleanup || want != nil):
		changes = append(changes, Change{Tag: "XMP-fujitag:all"})
	}

	if len(changes) > 0 {
		changes = append(changes, Change{Tag: "XMP-xmp:MetadataDate", Values: []string{"now"}})
	}
	return changes, notes
}

// Description lines fujitag owns, by their prefix. "Recipe:", "Film Sim:"
// and "Film Simulation:" are from earlier versions, and still removed.
var ownLinePrefixes = []string{"Recipe:", "Film Sim:", "Film Simulation:", "Settings:", "Differs:"}

// IsOwnLine reports whether a description line is one fujitag wrote.
func IsOwnLine(line string) bool {
	line = strings.TrimSpace(line)
	return slices.ContainsFunc(ownLinePrefixes, func(p string) bool { return strings.HasPrefix(line, p) })
}

// MergeLines replaces fujitag's lines in a description with ours, keeping
// all other text. Our lines go where the old ones were, or at the end. With
// no lines of ours, fujitag's lines are just removed.
func MergeLines(text string, ours []string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var out []string
	at := -1
	if text != "" {
		for l := range strings.SplitSeq(text, "\n") {
			if IsOwnLine(l) {
				if at < 0 {
					at = len(out)
				}
				continue
			}
			out = append(out, l)
		}
	}
	for len(out) > 0 && strings.TrimSpace(out[len(out)-1]) == "" {
		out = out[:len(out)-1]
	}
	if at < 0 || at > len(out) {
		at = len(out)
	}
	out = slices.Insert(out, at, ours...)
	return strings.Join(out, "\n")
}

var ownKeywordPrefixes = []string{"Recipe: ", "Film Sim: ", "Film Simulation: "}

// IsOwnKeyword reports whether a keyword is one of fujitag's prefixed ones.
func IsOwnKeyword(k string) bool {
	return slices.ContainsFunc(ownKeywordPrefixes, func(p string) bool { return strings.HasPrefix(k, p) })
}

func isOwnHierarchical(k string) bool {
	for _, p := range []string{"Recipe|", "Film Sim|", "Film Simulation|"} {
		if strings.HasPrefix(k, p) {
			return true
		}
	}
	return false
}

// TitleFor is the title fujitag writes: the file name (without extension)
// and the recipe, e.g. "DSCF0001 - Kodak Gold 200 (Classic Chrome)",
// "DSCF0001 - Like Kodak Gold 200 (Classic Chrome)" or "DSCF0001 - Velvia".
// Apple Photos shows the file name when there is no title, so it's kept.
func TitleFor(name, recipeName, match, sim string) string {
	if name == "" {
		return recipeTitle(recipeName, match, sim)
	}
	return name + titleSep + recipeTitle(recipeName, match, sim)
}

const titleSep = " - "

// recipeTitle is the recipe part of the title.
func recipeTitle(recipeName, match, sim string) string {
	switch {
	case recipeName == "" || match == "none":
		return sim
	case match == "partial":
		return "Like " + recipeName + " (" + sim + ")"
	default:
		return recipeName + " (" + sim + ")"
	}
}

var (
	titleRE    = regexp.MustCompile(`^(?:≈ |Like )?.+ \(([^()]+)\)$`) // "≈ " from earlier versions
	oldTitleRE = regexp.MustCompile(`^.+ · (.+)$`)                    // the old script's "Kodak Gold 200 · Classic Chrome"
)

// IsOwnTitle reports whether a title is one fujitag (or the old
// fuji-filmsim-to-xmp script) wrote: what the fujitag fields say it wrote,
// or, without those, a title of fujitag's form ending in a film simulation.
func IsOwnTitle(title string, fujitag map[string]string) bool {
	// The file name in front is optional: titles written before it was
	// added have none.
	if _, rest, ok := strings.Cut(title, titleSep); ok && !strings.ContainsAny(title[:len(title)-len(rest)-len(titleSep)], " ") {
		title = rest
	}
	if sim := fujitag["FilmSimulation"]; sim != "" {
		own := recipeTitle(fujitag["Recipe"], fujitag["Match"], sim)
		return title == own || title == strings.Replace(own, "Like ", "≈ ", 1) // "≈" before 2026-12-13
	}
	if isFilmSim(title) {
		return true
	}
	for _, re := range []*regexp.Regexp{titleRE, oldTitleRE} {
		if m := re.FindStringSubmatch(title); m != nil && isFilmSim(m[1]) {
			return true
		}
	}
	return false
}

func isFilmSim(s string) bool {
	return slices.ContainsFunc(recipe.FilmSimulations, func(f string) bool { return strings.EqualFold(f, s) })
}

func nonEmpty(v string) []string {
	if v == "" {
		return nil
	}
	return []string{v}
}

func str(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case []any:
		parts := make([]string, len(x))
		for i, p := range x {
			parts[i] = str(p)
		}
		return strings.Join(parts, ", ")
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	default:
		return ""
	}
}

func list(v any) []string {
	switch x := v.(type) {
	case nil:
		return nil
	case []any:
		out := make([]string, 0, len(x))
		for _, p := range x {
			out = append(out, str(p))
		}
		return out
	default:
		return []string{str(x)}
	}
}
