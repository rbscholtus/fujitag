package tag

import (
	"context"
	"image"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/rbscholtus/fujitag/internal/photo"
)

// TestExifToolRoundTrip writes with the real ExifTool, reads back, and checks
// that a second run changes nothing. Skipped when ExifTool isn't installed, except
// in CI, where that means the workflow is broken.
func TestExifToolRoundTrip(t *testing.T) {
	et, err := exec.LookPath("exiftool")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("exiftool not installed: writing can't be tested")
		}
		t.Skip("exiftool not installed")
	}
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
		if msg, err := Apply(ctx, et, cfg, ts, false); err != nil {
			t.Fatalf("apply: %v\n%s", err, msg)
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

	// ExifTool never renames over an existing file.
	if err := os.WriteFile(shared, []byte("<x:xmpmeta xmlns:x='adobe:ns:meta/'/>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(ctx, et, cfg, []Target{{Path: shared, Kind: Sidecar, Rename: filepath.Base(side)}}, false); err == nil {
		t.Error("renamed over an existing sidecar")
	}
	if objs, _ := photo.ReadExifTool(ctx, et, cfg, ReadTags, []string{side}); len(objs) != 1 || objs[0]["XMP-xmp:Rating"] != 3.0 {
		t.Errorf("existing sidecar changed: %v", objs)
	}
}
