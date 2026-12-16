package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/rbscholtus/fujitag/internal/match"
	"github.com/rbscholtus/fujitag/internal/photo"
	"github.com/rbscholtus/fujitag/internal/recipe"
	"github.com/rbscholtus/fujitag/internal/scrape"
	"github.com/rbscholtus/fujitag/internal/tag"
)

const tagHelp = `Usage: fujitag tag [flags] PHOTO|FOLDER...

Finds the film simulation recipe each photo was taken with, and records it as
title, description and keywords: in the JPEG/HEIF, and in the sidecar
DSCF1234.xmp when there is a RAF. RAF files are never changed, and your own
titles, descriptions and keywords are kept. Folders are searched recursively.

Needs ExifTool, and the recipe list made by "fujitag scrape". Flags go before
the photos and folders.

Examples:
  fujitag tag -dry-run -out matches.csv ~/Pictures/2026-12-12
                                see what it would do; changes no photos
  fujitag tag ~/Pictures/2026-12-12
                                do it
  fujitag tag -write sidecar ~/Pictures/2026-12-12
                                only write sidecars, not the JPEG/HEIF files
  fujitag tag -field title,keywords ~/Pictures/2026-12-12
                                leave out the description
`

type tagFlags struct {
	recipes, out, exiftool, fromJSON, write, fields string
	dryRun, noCleanup, noFujitag, force, backup     bool
	cfg                                             match.Config
}

func cmdTag(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	data, err := dataDir()
	if err != nil {
		return err
	}
	fset := flag.NewFlagSet("tag", flag.ContinueOnError)
	f := tagFlags{cfg: match.Default}
	fset.StringVar(&f.recipes, "recipes", filepath.Join(data, recipesFile), "recipes `file` made by \"fujitag scrape\"")
	fset.BoolVar(&f.dryRun, "dry-run", false, "change nothing; write a CSV of the matches and the changes that would be made")
	fset.StringVar(&f.out, "out", "", "CSV `file` to write (- for standard output; default - with -dry-run, none otherwise)")
	fset.StringVar(&f.write, "write", writeBoth, "`where` to record the recipe: both (in the JPEG/HEIF, and in DSCF1234.xmp when there is a RAF), jpeg (only in the JPEG/HEIF) or sidecar (only in DSCF1234.xmp)")
	fset.StringVar(&f.fields, "field", "title,description,keywords", "`fields` to write, comma-separated: title, description, keywords")
	fset.BoolVar(&f.noFujitag, "no-fujitag-fields", false, "don't write the fujitag: XMP fields")
	fset.BoolVar(&f.noCleanup, "no-cleanup", false, "don't remove fujitag's information from fields and places not written to")
	fset.BoolVar(&f.force, "force", false, "overwrite a title fujitag didn't write (with -field title)")
	fset.BoolVar(&f.backup, "backup", false, "keep ExifTool's _original copies of changed files")
	fset.StringVar(&f.exiftool, "exiftool", "exiftool", "ExifTool `command`")
	fset.StringVar(&f.fromJSON, "from-json", "", "with -dry-run: read the photos' tags from this ExifTool JSON `file` (exiftool -j -n -G1) instead of running ExifTool")
	fset.Float64Var(&f.cfg.Threshold, "threshold", f.cfg.Threshold, "highest score that still counts as a partial match")
	fset.Float64Var(&f.cfg.Gap, "gap", f.cfg.Gap, "how many points the next best recipe must be behind for a partial match")
	if help, err := parseFlags(fset, args, tagHelp, stdout); help || err != nil {
		return err
	}
	opt, err := f.options()
	if err != nil {
		return err
	}
	if f.fromJSON != "" && !f.dryRun {
		return errors.New("tag: -from-json needs -dry-run: there are no files to write to")
	}
	if (fset.NArg() == 0) == (f.fromJSON == "") {
		return errors.New("tag: give photos or folders, or -from-json")
	}
	if f.out == "" && f.dryRun {
		f.out = "-"
	}

	if f.fromJSON == "" {
		if err := checkExifTool(f.exiftool); err != nil {
			return err
		}
	}
	recipes, err := loadRecipes(f.recipes)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "fujitag")
	if err != nil {
		return fmt.Errorf("tag: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	cfgPath, err := tag.WriteConfig(dir)
	if err != nil {
		return err
	}

	objs, err := f.read(ctx, cfgPath, fset.Args())
	if err != nil {
		return err
	}
	m := &match.Matcher{Recipes: recipes, Config: f.cfg}
	rows, targets, counts := plan(m, objs, opt, f.write, stderr)

	if f.out != "" {
		if err := writeCSV(f.out, stdout, rows); err != nil {
			return err
		}
	}
	summary := fmt.Sprintf("%d exact, %d partial, %d without recipe", counts[match.Exact], counts[match.Partial], counts[match.None])
	if f.dryRun {
		fmt.Fprintf(stderr, "%s; %d files would change (dry run)\n", summary, len(targets))
		return nil
	}
	msg, err := tag.Apply(ctx, f.exiftool, cfgPath, targets, f.backup)
	if msg != "" && err != nil {
		fmt.Fprintln(stderr, msg)
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "%s; %d files changed\n", summary, len(targets))
	return nil
}

// checkExifTool explains how to get ExifTool if it isn't there.
func checkExifTool(command string) error {
	if _, err := exec.LookPath(command); err != nil {
		return fmt.Errorf(`ExifTool is needed to read and write photo metadata, but %q wasn't found.
Install it with:  brew install exiftool
(or see https://exiftool.org; use -exiftool if it's somewhere else)`, command)
	}
	return nil
}

func (f *tagFlags) options() (tag.Options, error) {
	opt := tag.Options{Fujitag: !f.noFujitag, Force: f.force, Cleanup: !f.noCleanup}
	for fl := range strings.SplitSeq(f.fields, ",") {
		fl = strings.ToLower(strings.TrimSpace(fl))
		switch fl {
		case tag.FieldDescription, tag.FieldTitle, tag.FieldKeywords:
			opt.Fields = append(opt.Fields, fl)
		default:
			return opt, fmt.Errorf("tag: unknown -field %q (description, title, keywords)", fl)
		}
	}
	if f.write != writeBoth && f.write != writeJPEG && f.write != writeSidecar {
		return opt, fmt.Errorf("tag: -write must be both, jpeg or sidecar, not %q", f.write)
	}
	return opt, nil
}

// read gets the tags of the photos and their sidecars, with one ExifTool run.
func (f *tagFlags) read(ctx context.Context, cfgPath string, args []string) ([]map[string]any, error) {
	if f.fromJSON != "" {
		fh, err := os.Open(f.fromJSON)
		if err != nil {
			return nil, fmt.Errorf("tag: %w", err)
		}
		defer func() { _ = fh.Close() }()
		return photo.ParseJSON(fh)
	}
	files, err := photoFiles(args)
	if err != nil {
		return nil, err
	}
	all := slices.Clone(files)
	seen := map[string]bool{}
	for _, p := range files {
		for _, sc := range existingSidecars(p) {
			if !seen[sc] {
				seen[sc] = true
				all = append(all, sc)
			}
		}
	}
	return photo.ReadExifTool(ctx, f.exiftool, cfgPath, tag.ReadTags, all)
}

// Write modes.
const (
	writeBoth    = "both"    // JPEG/HEIF embedded, plus DSCF1234.xmp when there is a RAF
	writeJPEG    = "jpeg"    // JPEG/HEIF embedded only
	writeSidecar = "sidecar" // only DSCF1234.xmp, shared by the RAF and the JPEG/HEIF
)

type row struct {
	file, camera, sim, result, recipe, variant, score, title, description, note, settings, changes string
}

// shot is one photo: a JPEG/HEIF, a RAF, or both (the same shot).
type shot struct {
	photo, raf string // paths; either may be empty
}

// shots groups files by name, so a RAW+JPEG pair is one shot.
func shots(objs []map[string]any) []shot {
	var order []string
	byBase := map[string]*shot{}
	for _, o := range objs {
		p := fileName(o)
		ext := filepath.Ext(p)
		isRAF := strings.EqualFold(ext, ".raf")
		if !isRAF && !isPhoto(p) {
			continue
		}
		base := strings.TrimSuffix(p, ext)
		s, ok := byBase[base]
		if !ok {
			s = &shot{}
			byBase[base] = s
			order = append(order, base)
		}
		if isRAF {
			s.raf = p
		} else if s.photo == "" {
			s.photo = p
		}
	}
	out := make([]shot, 0, len(order))
	for _, b := range order {
		out = append(out, *byBase[b])
	}
	return out
}

// plan matches every shot and works out the changes for its files: the
// JPEG/HEIF and the shared sidecar DSCF1234.xmp. The RAF itself is never
// written. Sidecars left empty by cleanup are deleted. A pair is matched on the
// JPEG/HEIF; a RAF on its own on the RAF.
func plan(m *match.Matcher, objs []map[string]any, opt tag.Options, mode string, stderr io.Writer) ([]row, []tag.Target, map[match.Kind]int) {
	byPath := map[string]map[string]any{}
	for _, o := range objs {
		byPath[fileName(o)] = o
	}
	var rows []row
	var targets []tag.Target
	counts := map[match.Kind]int{}
	for _, s := range shots(objs) {
		src := s.photo
		if src == "" {
			src = s.raf
		}
		sh, err := photo.Decode(byPath[src])
		if err != nil {
			fmt.Fprintln(stderr, "skipped:", err)
			continue
		}
		res := m.Match(sh)
		counts[res.Kind]++
		out := tag.NewOutput(res, sh, version, filepath.Base(strings.TrimSuffix(src, filepath.Ext(src))))

		var ts []tag.Target
		add := func(p string, k tag.Kind, want *tag.Output) {
			obj, exists := byPath[p]
			if want == nil && (!opt.Cleanup || !exists) {
				return
			}
			fields := tag.Fields{Fujitag: map[string]string{}}
			if exists {
				fields = tag.ReadFields(obj)
			}
			changes, notes := tag.Plan(k, fields, want, opt)
			for _, n := range notes {
				fmt.Fprintf(stderr, "%s: %s\n", p, n)
			}
			switch {
			case len(changes) == 0:
			case want == nil && k == tag.Sidecar && tag.LeavesEmpty(obj, changes):
				ts = append(ts, tag.Target{Path: p, Kind: k, Delete: true})
			default:
				ts = append(ts, tag.Target{Path: p, Kind: k, Changes: changes})
			}
		}
		pick := func(write bool) *tag.Output {
			if write {
				return out
			}
			return nil
		}
		if s.photo != "" {
			kind := tag.JPEG
			if e := strings.ToLower(filepath.Ext(s.photo)); e != ".jpg" && e != ".jpeg" {
				kind = tag.HEIF
			}
			add(s.photo, kind, pick(mode != writeSidecar))
			// DSCF1234.JPG.xmp is no longer used: only cleaned (and deleted if empty).
			for _, ext := range []string{".xmp", ".XMP"} {
				add(s.photo+ext, tag.Sidecar, nil)
			}
		}
		// The shared sidecar DSCF1234.xmp: in sidecar mode always, in both
		// mode when there is a RAF.
		shared := mode == writeSidecar || (mode == writeBoth && s.raf != "")
		for _, sc := range sharedSidecars(strings.TrimSuffix(src, filepath.Ext(src)), shared, byPath) {
			add(sc, tag.Sidecar, pick(shared))
		}
		targets = append(targets, ts...)

		r := row{file: src, camera: sh.Model, sim: first(sh.FilmSimulation), result: string(res.Kind),
			title: out.Title, description: strings.Join(out.DescLines, " / "), note: match.Note(res, sh),
			settings: match.SettingsText(&sh.Settings), changes: changesText(ts)}
		if s.photo != "" && s.raf != "" {
			r.file += " + " + filepath.Ext(s.raf)
		}
		if len(res.Matches) > 0 {
			c := res.Matches[0]
			r.recipe, r.variant = out.Fujitag["Recipe"], match.VariantText(c)
			r.score = strconv.FormatFloat(c.Score, 'f', -1, 64)
		}
		rows = append(rows, r)
	}
	return rows, targets, counts
}

func changesText(ts []tag.Target) string {
	parts := make([]string, 0, len(ts))
	for _, t := range ts {
		if t.Delete {
			parts = append(parts, filepath.Base(t.Path)+": delete (empty)")
			continue
		}
		var tags []string
		fujitag := 0
		for _, c := range t.Changes {
			switch {
			case c.Tag == "XMP-xmp:MetadataDate":
				continue
			case c.Tag == "XMP-fujitag:all":
				tags = append(tags, "-fujitag")
			case strings.HasPrefix(c.Tag, "XMP-fujitag:"):
				fujitag++
			case len(c.Values) == 0 && !c.List:
				tags = append(tags, "-"+c.Tag[strings.Index(c.Tag, ":")+1:])
			default:
				tags = append(tags, c.Tag[strings.Index(c.Tag, ":")+1:])
			}
		}
		if fujitag > 0 {
			tags = append(tags, fmt.Sprintf("fujitag(%d)", fujitag))
		}
		parts = append(parts, filepath.Base(t.Path)+": "+strings.Join(tags, " "))
	}
	return strings.Join(parts, "; ")
}

func writeCSV(path string, stdout io.Writer, rows []row) (err error) {
	w := stdout
	if path != "-" {
		f, err := os.Create(path)
		if err != nil {
			return fmt.Errorf("tag: %w", err)
		}
		defer func() {
			if cerr := f.Close(); err == nil {
				err = cerr
			}
		}()
		w = f
	}
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"file", "camera", "film_simulation", "result", "recipe", "variant", "score", "title", "description", "note", "settings", "changes"})
	for _, r := range rows {
		_ = cw.Write([]string{r.file, r.camera, r.sim, r.result, r.recipe, r.variant, r.score, r.title, r.description, r.note, r.settings, r.changes})
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return fmt.Errorf("write csv: %w", err)
	}
	return nil
}

// sharedSidecars are the shot's sidecars, DSCF1234.xmp, shared by the RAF and
// the JPEG/HEIF: the existing ones in either case, or, when create is set,
// the name to create.
func sharedSidecars(base string, create bool, known map[string]map[string]any) []string {
	var out []string
	for _, ext := range []string{".xmp", ".XMP"} {
		if _, ok := known[base+ext]; ok {
			out = append(out, base+ext)
		}
	}
	if len(out) == 0 && create {
		out = append(out, base+".xmp")
	}
	return out
}

// existingSidecars lists the sidecars of a photo that exist on disk.
func existingSidecars(path string) []string {
	base := strings.TrimSuffix(path, filepath.Ext(path))
	var out []string
	var seen []os.FileInfo
	for _, p := range []string{path + ".xmp", path + ".XMP", base + ".xmp", base + ".XMP"} {
		fi, err := os.Stat(p)
		if err != nil || slices.ContainsFunc(seen, func(s os.FileInfo) bool { return os.SameFile(s, fi) }) {
			continue
		}
		seen = append(seen, fi)
		out = append(out, p)
	}
	return out
}

func loadRecipes(path string) ([]*recipe.Recipe, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("there is no recipe list yet: run \"fujitag scrape\" first (looked for %s)", path)
	}
	if err != nil {
		return nil, fmt.Errorf("recipes: %w", err)
	}
	var f scrape.File
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return f.Recipes, nil
}

// photoFiles expands folders into the JPEG, HEIF and RAF files in them. RAF
// files are read, never written. Hidden folders and macOS "._" files are
// skipped.
func photoFiles(args []string) ([]string, error) {
	var files []string
	for _, a := range args {
		err := filepath.WalkDir(a, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && path != a && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			if !d.IsDir() && (isPhoto(path) || strings.EqualFold(filepath.Ext(path), ".raf")) && !strings.HasPrefix(d.Name(), "._") {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("tag: %w", err)
		}
	}
	return files, nil
}

func isPhoto(path string) bool { return tag.IsPhotoExt(filepath.Ext(path)) }

func fileName(o map[string]any) string {
	if s, ok := o["SourceFile"].(string); ok {
		return s
	}
	return ""
}

func first(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}
