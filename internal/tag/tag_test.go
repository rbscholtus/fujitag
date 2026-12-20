package tag

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMergeLines(t *testing.T) {
	ours := []string{"Recipe: Kodak Gold 200 (Classic Chrome)"}
	tests := []struct {
		name, text string
		ours       []string
		want       string
	}{
		{"empty", "", ours, "Recipe: Kodak Gold 200 (Classic Chrome)"},
		{"user text kept, ours appended", "Sunset at the harbour", ours, "Sunset at the harbour\nRecipe: Kodak Gold 200 (Classic Chrome)"},
		{"replaced in place", "Before\nRecipe: Old (Velvia)\nAfter", ours, "Before\nRecipe: Kodak Gold 200 (Classic Chrome)\nAfter"},
		{"old prefix and settings line replaced", "Film Simulation: Velvia\nSettings: Velvia · DR400\nMine", ours, "Recipe: Kodak Gold 200 (Classic Chrome)\nMine"},
		{"v0.1.0-rc.1 lines replaced by more lines", "Mine\nRecipe: Velvia · DR400\nDiffers: DR400 (recipe DR200)\nAfter",
			[]string{"Recipe: Like X (Velvia)", "Differs: DR400 (recipe DR200)", "Settings: DR400"},
			"Mine\nRecipe: Like X (Velvia)\nDiffers: DR400 (recipe DR200)\nSettings: DR400\nAfter"},
		{"removed", "Mine\nFilm Sim: Velvia", nil, "Mine"},
		{"only ours removed leaves nothing", "Film Sim: Velvia", nil, ""},
		{"windows line ends", "Mine\r\nRecipe: X (Velvia)", nil, "Mine"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MergeLines(tt.text, tt.ours); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTitleFor(t *testing.T) {
	tests := []struct{ name, recipe, match, sim, want string }{
		{"DSCF0001", "Kodak Gold 200", "exact", "Classic Chrome", "DSCF0001 - Kodak Gold 200 (Classic Chrome)"},
		{"DSCF0001", "Kodak Gold 200", "partial", "Classic Chrome", "DSCF0001 - Like Kodak Gold 200 (Classic Chrome)"},
		{"DSCF0001", "", "none", "Sepia", "DSCF0001 - Sepia"},
		{"", "", "none", "Sepia", "Sepia"},
	}
	for _, tt := range tests {
		if got := TitleFor(tt.name, tt.recipe, tt.match, tt.sim); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}

func TestIsOwnTitle(t *testing.T) {
	fields := map[string]string{"FilmSimulation": "Classic Chrome", "Recipe": "Kodak Gold 200", "Match": "partial"}
	tests := []struct {
		title   string
		fujitag map[string]string
		want    bool
	}{
		{"Like Kodak Gold 200 (Classic Chrome)", fields, true},
		{"≈ Kodak Gold 200 (Classic Chrome)", fields, true},
		{"Kodak Gold 200 (Classic Chrome)", fields, false}, // not what we wrote last time
		{"DSCF0001 - ≈ Kodak Gold 200 (Classic Chrome)", fields, true},
		{"DSCF0001 - Velvia", nil, true},
		{"DSCF0001 - ≈ Kodak Gold 200 (Classic Chrome)", nil, true},
		{"Harbour at dusk - Velvia", nil, false}, // a user's title with spaces before the dash
		{"Harbour at dusk", nil, false},
		{"Velvia", nil, true},
		{"Kodak Gold 200 (Classic Chrome)", nil, true},
		{"≈ Kodak Gold 200 (Classic Chrome)", nil, true},
		{"Kodak Gold 200 · Classic Chrome", nil, true}, // old script
		{"Lunch (with Anna)", nil, false},
	}
	for _, tt := range tests {
		if got := IsOwnTitle(tt.title, tt.fujitag); got != tt.want {
			t.Errorf("IsOwnTitle(%q, %v) = %v, want %v", tt.title, tt.fujitag, got, tt.want)
		}
	}
}

func output() *Output {
	return &Output{
		DescLines:    []string{"Recipe: Kodak Gold 200 (Classic Chrome)"},
		Title:        "Kodak Gold 200 (Classic Chrome)",
		Keywords:     []string{"Film Sim: Classic Chrome", "Recipe: Kodak Gold 200"},
		Hierarchical: []string{"Film Sim|Classic Chrome", "Recipe|Kodak Gold 200"},
		Fujitag:      map[string]string{"FilmSimulation": "Classic Chrome", "Recipe": "Kodak Gold 200", "Match": "exact", "Score": "0"},
	}
}

func tagsOf(changes []Change) []string {
	out := make([]string, 0, len(changes))
	for _, c := range changes {
		out = append(out, c.Tag)
	}
	return out
}

func valueOf(changes []Change, tag string) []string {
	for _, c := range changes {
		if c.Tag == tag {
			return c.Values
		}
	}
	return nil
}

func TestPlan(t *testing.T) {
	desc := Options{Fields: []string{FieldDescription}, Fujitag: true, Cleanup: true}

	t.Run("description written to XMP and IPTC, user caption kept", func(t *testing.T) {
		ch, _ := Plan(JPEG, Fields{Caption: "My caption"}, output(), desc)
		want := "My caption\nRecipe: Kodak Gold 200 (Classic Chrome)"
		if got := valueOf(ch, "XMP-dc:Description"); !slices.Equal(got, []string{want}) {
			t.Errorf("XMP description = %q", got)
		}
		if got := valueOf(ch, "IPTC:Caption-Abstract"); !slices.Equal(got, []string{want}) {
			t.Errorf("IPTC caption = %q", got)
		}
		if !slices.Contains(tagsOf(ch), "XMP-fujitag:Recipe") || !slices.Contains(tagsOf(ch), "XMP-xmp:MetadataDate") {
			t.Errorf("tags = %v", tagsOf(ch))
		}
	})

	t.Run("HEIF has no IPTC", func(t *testing.T) {
		ch, _ := Plan(HEIF, Fields{}, output(), desc)
		for _, tg := range tagsOf(ch) {
			if strings.HasPrefix(tg, "IPTC:") {
				t.Errorf("IPTC tag for HEIF: %s", tg)
			}
		}
	})

	t.Run("already up to date: nothing", func(t *testing.T) {
		o := output()
		cur := Fields{Description: o.DescLines[0], Caption: o.DescLines[0], Fujitag: map[string]string{}}
		for _, k := range FujitagFields {
			cur.Fujitag[k] = o.Fujitag[k]
		}
		if ch, _ := Plan(JPEG, cur, o, desc); len(ch) != 0 {
			t.Errorf("changes = %v", tagsOf(ch))
		}
	})

	t.Run("title the user wrote is kept", func(t *testing.T) {
		opt := Options{Fields: []string{FieldTitle}}
		ch, notes := Plan(HEIF, Fields{Title: "Harbour at dusk"}, output(), opt)
		if slices.Contains(tagsOf(ch), "XMP-dc:Title") || len(notes) != 1 {
			t.Errorf("changes %v, notes %v", tagsOf(ch), notes)
		}
		opt.Force = true
		ch, _ = Plan(HEIF, Fields{Title: "Harbour at dusk"}, output(), opt)
		if !slices.Equal(valueOf(ch, "XMP-dc:Title"), []string{"Kodak Gold 200 (Classic Chrome)"}) {
			t.Errorf("forced title not written: %v", ch)
		}
	})

	t.Run("switching fields removes our old title, keeps a user's", func(t *testing.T) {
		ch, _ := Plan(HEIF, Fields{Title: "Velvia"}, output(), desc)
		if c := find(ch, "XMP-dc:Title"); c == nil || len(c.Values) != 0 {
			t.Errorf("our old title not removed: %v", ch)
		}
		ch, _ = Plan(HEIF, Fields{Title: "Harbour at dusk"}, output(), desc)
		if find(ch, "XMP-dc:Title") != nil {
			t.Error("user title touched")
		}
	})

	t.Run("keywords: ours replaced, the user's kept", func(t *testing.T) {
		opt := Options{Fields: []string{FieldKeywords}}
		cur := Fields{Subject: []string{"harbour", "Film Simulation: Velvia"}, Keywords: []string{"harbour"}}
		ch, _ := Plan(JPEG, cur, output(), opt)
		want := []string{"harbour", "Film Sim: Classic Chrome", "Recipe: Kodak Gold 200"}
		if got := valueOf(ch, "XMP-dc:Subject"); !slices.Equal(got, want) {
			t.Errorf("subject = %v", got)
		}
		if got := valueOf(ch, "IPTC:Keywords"); !slices.Equal(got, want) {
			t.Errorf("keywords = %v", got)
		}
	})

	t.Run("cleanup of a place not written to", func(t *testing.T) {
		cur := Fields{
			Description: "Mine\nRecipe: X (Velvia)", Title: "Velvia", Subject: []string{"a", "Recipe: X"},
			Fujitag: map[string]string{"Recipe": "X"},
		}
		ch, _ := Plan(Sidecar, cur, nil, desc)
		if !slices.Equal(valueOf(ch, "XMP-dc:Description"), []string{"Mine"}) ||
			find(ch, "XMP-dc:Title") == nil || !slices.Equal(valueOf(ch, "XMP-dc:Subject"), []string{"a"}) ||
			find(ch, "XMP-fujitag:all") == nil {
			t.Errorf("changes = %+v", ch)
		}
	})

	t.Run("no cleanup: only chosen fields", func(t *testing.T) {
		opt := Options{Fields: []string{FieldDescription}}
		ch, _ := Plan(HEIF, Fields{Title: "Velvia", Subject: []string{"Recipe: X"}}, output(), opt)
		if find(ch, "XMP-dc:Title") != nil || find(ch, "XMP-dc:Subject") != nil {
			t.Errorf("changes = %v", tagsOf(ch))
		}
	})
}

func find(changes []Change, tag string) *Change {
	for i := range changes {
		if changes[i].Tag == tag {
			return &changes[i]
		}
	}
	return nil
}

// A file isn't rewritten only because a newer fujitag looks at it, but any
// other change records the version that made it.
func TestPlanVersion(t *testing.T) {
	opt := Options{Fields: []string{FieldTitle}, Fujitag: true}
	want := output()
	want.Fujitag["Version"] = "v0.2.0"
	written := func(version string) Fields {
		f := Fields{Title: want.Title, Fujitag: maps.Clone(want.Fujitag)}
		f.Fujitag["Version"] = version
		return f
	}
	const versionTag = "XMP-fujitag:Version"

	if ch, _ := Plan(Sidecar, written("v0.1.0"), want, opt); len(ch) != 0 {
		t.Errorf("only the version differs: changes %v", tagsOf(ch))
	}
	if ch, _ := Plan(Sidecar, written(""), want, opt); !slices.Equal(valueOf(ch, versionTag), []string{"v0.2.0"}) {
		t.Errorf("no version yet: changes %v", tagsOf(ch))
	}
	old := written("v0.1.0")
	old.Fujitag["Recipe"] = "Old"
	if ch, _ := Plan(Sidecar, old, want, opt); !slices.Equal(valueOf(ch, versionTag), []string{"v0.2.0"}) {
		t.Errorf("recipe changed: changes %v", tagsOf(ch))
	}
}

func TestSafe(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "DSCF0001.RAF"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	in := func(name string) string { return filepath.Join(dir, name) }
	recipe := []Change{{Tag: "XMP-dc:Description", Values: []string{"Mine\nSettings: Velvia"}}}
	clean := []Change{{Tag: "XMP-dc:Description", Values: []string{"Mine"}}, {Tag: "XMP-fujitag:all"}, {Tag: "XMP-xmp:MetadataDate", Values: []string{"now"}}}
	tests := []struct {
		t  Target
		ok bool
	}{
		{Target{Path: in("DSCF0001.RAF"), Changes: clean}, false},
		{Target{Path: in("DSCF0001.RAF"), Delete: true}, false},
		{Target{Path: in("DSCF0001.JPG"), Delete: true}, false},
		{Target{Path: in("DSCF0001.xmp"), Changes: recipe}, true},      // the RAF exists
		{Target{Path: in("DSCF0001.RAF.xmp"), Changes: recipe}, true},  // its RAF exists
		{Target{Path: in("DSCF0001.JPG.xmp"), Changes: recipe}, false}, // no JPG
		{Target{Path: in("DSCF0002.xmp"), Changes: recipe}, false},     // no photo
		{Target{Path: in("DSCF0002.xmp"), Changes: recipe, Rename: "DSCF0001.RAF.xmp"}, true},
		{Target{Path: in("DSCF0002.xmp"), Changes: clean, Rename: "DSCF0002.RAF.xmp"}, true},
		{Target{Path: in("DSCF0002.xmp"), Changes: recipe, Rename: "DSCF0002.RAF.xmp"}, false}, // no RAF
		{Target{Path: in("DSCF0001.xmp"), Rename: "DSCF0001.RAF"}, false},
		{Target{Path: in("DSCF0001.xmp"), Rename: "../DSCF0001.RAF.xmp"}, false},
		{Target{Path: in("DSCF0001.JPG"), Rename: "DSCF0001.xmp"}, false},
		{Target{Path: in("DSCF0001.xmp"), Delete: true, Rename: "DSCF0001.RAF.xmp"}, false},
		{Target{Path: in("DSCF0002.xmp"), Changes: []Change{{Tag: "XMP-fujitag:Recipe", Values: []string{"X"}}}}, false},
		{Target{Path: in("DSCF0002.xmp"), Changes: clean}, true},
		{Target{Path: in("DSCF0002.xmp"), Delete: true}, true},
		{Target{Path: in("DSCF0002.JPG"), Changes: recipe}, true},
	}
	for _, tt := range tests {
		if err := Safe(tt.t); (err == nil) != tt.ok {
			t.Errorf("Safe(%s, delete %v, rename %q) = %v, want ok %v", filepath.Base(tt.t.Path), tt.t.Delete, tt.t.Rename, err, tt.ok)
		}
	}
}

func TestLeavesEmpty(t *testing.T) {
	obj := map[string]any{
		"SourceFile": "DSCF0001.xmp", "XMP-x:XMPToolkit": "Image::ExifTool", "XMP-xmp:MetadataDate": "2026",
		"XMP-dc:Title": "Velvia", "XMP-fujitag:Recipe": "X",
	}
	removeTitle := []Change{{Tag: "XMP-dc:Title"}, {Tag: "XMP-fujitag:all"}}
	if !LeavesEmpty(obj, removeTitle) {
		t.Error("only fujitag's data: want empty")
	}
	obj["XMP-xmp:Rating"] = 3.0
	if LeavesEmpty(obj, removeTitle) {
		t.Error("a rating is left: want not empty")
	}
	delete(obj, "XMP-xmp:Rating")
	obj["XMP-photoshop:SidecarForExtension"] = "RAF" // FastRawViewer's
	if !LeavesEmpty(obj, removeTitle) {
		t.Error("only FastRawViewer's SidecarForExtension is left: want empty")
	}
	obj["XMP-dc:Subject"] = []any{"harbour"}
	keepKeyword := []Change{{Tag: "XMP-dc:Title"}, {Tag: "XMP-fujitag:all"}, {Tag: "XMP-dc:Subject", Values: []string{"harbour"}, List: true}}
	if LeavesEmpty(obj, keepKeyword) {
		t.Error("a keyword is left: want not empty")
	}
}

func TestArgsEscape(t *testing.T) {
	tg := Target{Path: "a.jpg", Kind: JPEG, Changes: []Change{
		{Tag: "XMP-dc:Description", Values: []string{"a\\b\nRecipe: X"}},
		{Tag: "XMP-dc:Subject", Values: []string{"k1", "k2"}, List: true},
		{Tag: "XMP-fujitag:all"},
	}}
	got := strings.Join(tg.Args(false), "|")
	want := `-ec|-P|-charset|filename=utf8|-overwrite_original|-IPTC:CodedCharacterSet=UTF8|` +
		`-XMP-dc:Description=a\\b\nRecipe: X|-XMP-dc:Subject=|-XMP-dc:Subject=k1|-XMP-dc:Subject=k2|-XMP-fujitag:all=|a.jpg|-execute`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	tg = Target{Path: "DSCF0001.xmp", Kind: Sidecar, Rename: "DSCF0001.RAF.xmp"}
	if got, want := strings.Join(tg.Args(true), "|"), `-ec|-P|-charset|filename=utf8|-FileName=DSCF0001.RAF.xmp|DSCF0001.xmp|-execute`; got != want {
		t.Errorf("rename: got %s, want %s", got, want)
	}
}
