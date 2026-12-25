package tag

import (
	"context"
	"errors"
	"image"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rbscholtus/fujitag/internal/photo"
)

// lookExifTool finds ExifTool. The test is skipped when it isn't installed,
// except in CI, where that means the workflow is broken.
func lookExifTool(t *testing.T) string {
	t.Helper()
	et, err := exec.LookPath("exiftool")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("exiftool not installed: writing can't be tested")
		}
		t.Skip("exiftool not installed")
	}
	return et
}

// TestExifToolRoundTrip writes with the real ExifTool, reads back, and checks
// that a second run changes nothing.
func TestExifToolRoundTrip(t *testing.T) {
	et := lookExifTool(t)
	dir := t.TempDir()
	img := filepath.Join(dir, "DSCF0001.JPG")
	f, err := os.Create(img)
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(f, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	cfg, err := WriteConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	read := func(path string) Fields {
		t.Helper()
		objs, err := photo.ReadExifTool(ctx, et, cfg, ReadTags, []string{path})
		if err != nil || len(objs) != 1 {
			t.Fatalf("read %s: %v", path, err)
		}
		return ReadFields(objs[0])
	}
	apply := func(ts ...Target) {
		t.Helper()
		rs, err := Apply(ctx, et, cfg, ts, false)
		if err != nil {
			t.Fatalf("apply: %v", err)
		}
		for _, r := range rs {
			if r.Err != nil {
				t.Fatalf("apply %s: %v", r.Target.Path, r.Err)
			}
		}
	}

	// The user's own caption and keyword, then fujitag with all fields.
	apply(Target{Path: img, Kind: JPEG, Changes: []Change{
		{Tag: "XMP-dc:Description", Values: []string{`Harbour \ dusk`}},
		{Tag: "IPTC:Caption-Abstract", Values: []string{`Harbour \ dusk`}},
		{Tag: "XMP-dc:Subject", Values: []string{"harbour"}, List: true},
	}})
	opt := Options{Fields: []string{FieldDescription, FieldTitle, FieldKeywords}, Fujitag: true, Cleanup: true}
	o := output()
	for _, k := range FujitagFields {
		if o.Fujitag[k] == "" {
			o.Fujitag[k] = "x"
		}
	}
	ch, _ := Plan(JPEG, read(img), o, opt)
	apply(Target{Path: img, Kind: JPEG, Changes: ch})

	got := read(img)
	if want := "Harbour \\ dusk\nRecipe: Kodak Gold 200 (Classic Chrome)"; got.Description != want || got.Caption != want {
		t.Errorf("description %q, caption %q", got.Description, got.Caption)
	}
	if got.Title != o.Title || got.ObjectName != o.Title {
		t.Errorf("title %q / %q", got.Title, got.ObjectName)
	}
	if !slices.Equal(got.Subject, []string{"harbour", "Film Sim: Classic Chrome", "Recipe: Kodak Gold 200"}) {
		t.Errorf("subject %v", got.Subject)
	}
	if got.Fujitag["Recipe"] != "Kodak Gold 200" || got.Fujitag["Score"] != "0" {
		t.Errorf("fujitag %v", got.Fujitag)
	}
	if ch, _ := Plan(JPEG, got, o, opt); len(ch) != 0 {
		t.Errorf("second run changes %v", tagsOf(ch))
	}

	// A sidecar is created from scratch, then cleaned: only the user's part stays.
	side := img + ".xmp"
	ch, _ = Plan(Sidecar, Fields{}, o, opt)
	apply(Target{Path: side, Kind: Sidecar, Changes: ch})
	if read(side).Fujitag["Recipe"] != "Kodak Gold 200" {
		t.Fatal("sidecar not written")
	}
	ch, _ = Plan(JPEG, read(img), nil, opt)
	apply(Target{Path: img, Kind: JPEG, Changes: ch})
	got = read(img)
	if got.Description != `Harbour \ dusk` || got.Title != "" || !slices.Equal(got.Subject, []string{"harbour"}) || len(got.Fujitag) != 0 {
		t.Errorf("after cleanup: %+v", got)
	}

	// The sidecar holds only fujitag's data: cleaning it means deleting it.
	objs, err := photo.ReadExifTool(ctx, et, cfg, ReadTags, []string{side})
	if err != nil {
		t.Fatal(err)
	}
	ch, _ = Plan(Sidecar, ReadFields(objs[0]), nil, opt)
	if !LeavesEmpty(objs[0], ch) {
		t.Fatalf("sidecar not empty after cleanup: %v", objs[0])
	}
	apply(Target{Path: side, Kind: Sidecar, Delete: true})
	if _, err := os.Stat(side); !os.IsNotExist(err) {
		t.Errorf("sidecar still there: %v", err)
	}

	// The shared DSCF0001.xmp of earlier versions, with the user's rating,
	// moves to the photo's own sidecar while fujitag's parts are removed.
	shared := filepath.Join(dir, "DSCF0001.xmp")
	ch, _ = Plan(Sidecar, Fields{}, o, opt)
	apply(Target{Path: shared, Kind: Sidecar, Changes: append(ch, Change{Tag: "XMP-xmp:Rating", Values: []string{"3"}})})
	ch, _ = Plan(Sidecar, read(shared), nil, opt)
	apply(Target{Path: shared, Kind: Sidecar, Changes: ch, Rename: filepath.Base(side)})
	if _, err := os.Stat(shared); !os.IsNotExist(err) {
		t.Errorf("shared sidecar still there: %v", err)
	}
	objs, err = photo.ReadExifTool(ctx, et, cfg, ReadTags, []string{side})
	if err != nil || len(objs) != 1 || objs[0]["XMP-xmp:Rating"] != 3.0 || len(ReadFields(objs[0]).Fujitag) != 0 {
		t.Errorf("moved sidecar: %v %v", objs, err)
	}
}

// One file that can't be written doesn't stop the others, and is the only one
// reported as failed. The failure here: ExifTool never renames over an
// existing file.
func TestApplyReportsPerFile(t *testing.T) {
	et := lookExifTool(t)
	dir := t.TempDir()
	cfg, err := WriteConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	file := func(name string) string { return filepath.Join(dir, name) }
	const existing = "<x:xmpmeta xmlns:x='adobe:ns:meta/'/>"
	for _, n := range []string{"DSCF0001.JPG", "DSCF0001.xmp", "DSCF0001.JPG.xmp", "DSCF0002.xmp"} {
		if err := os.WriteFile(file(n), []byte(existing), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	date := []Change{{Tag: "XMP-xmp:MetadataDate", Values: []string{"2026:12:25 12:00:00"}}}
	rs, err := Apply(context.Background(), et, cfg, []Target{
		{Path: file("DSCF0002.xmp"), Kind: Sidecar, Changes: date},
		{Path: file("DSCF0001.xmp"), Kind: Sidecar, Rename: "DSCF0001.JPG.xmp"},
		{Path: file("DSCF0003.xmp"), Kind: Sidecar, Changes: date},
	}, false)
	if err != nil || len(rs) != 3 {
		t.Fatalf("apply: %v %v", rs, err)
	}
	if rs[0].Action != Updated || rs[1].Action != Failed || rs[2].Action != Created {
		t.Errorf("actions %s %s %s", rs[0].Action, rs[1].Action, rs[2].Action)
	}
	if rs[1].Err == nil || !strings.Contains(rs[1].Err.Error(), "already exists") || strings.Contains(rs[1].Err.Error(), "{fujitag") {
		t.Errorf("error %v", rs[1].Err)
	}
	if got, err := os.ReadFile(file("DSCF0001.JPG.xmp")); err != nil || string(got) != existing {
		t.Errorf("existing sidecar changed: %q %v", got, err)
	}
}

// An interrupted run: the files ExifTool didn't get to are failed.
func TestReadResults(t *testing.T) {
	rs := []Result{
		{Target: Target{Path: "a.JPG"}, Action: Updated},
		{Target: Target{Path: "b.xmp", Delete: true}, Action: Deleted},
		{Target: Target{Path: "c.JPG"}, Action: Updated},
		{Target: Target{Path: "d.JPG"}, Action: Updated},
	}
	readResults(rs, "    1 image files updated\n{fujitag 0}0\n    0 image files updated\n{fujitag 2}1\n",
		"Warning: odd\n{fujitag 0}\nError: disk full - c.JPG\n{fujitag 2}\n", errors.New("killed"))
	if rs[0].Err != nil || rs[0].Action != Updated || rs[1].Action != Deleted {
		t.Errorf("succeeded: %+v", rs[:2])
	}
	if rs[2].Action != Failed || rs[2].Err == nil || rs[2].Err.Error() != "Error: disk full - c.JPG" {
		t.Errorf("failed: %+v", rs[2])
	}
	if rs[3].Action != Failed || rs[3].Err == nil || !strings.Contains(rs[3].Err.Error(), "killed") {
		t.Errorf("not reached: %+v", rs[3])
	}
}
