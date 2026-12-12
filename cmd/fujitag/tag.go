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

type tagFlags struct {
	recipes, out, exiftool, fromJSON, write, fields string
	dryRun, noCleanup, noFujitag, force, backup     bool
	descSettings                                    bool
	cfg                                             match.Config
}

func cmdTag(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	fset := flag.NewFlagSet("tag", flag.ContinueOnError)
	fset.SetOutput(stderr)
	f := tagFlags{cfg: match.Default}
	fset.StringVar(&f.recipes, "recipes", "recipes.json", "recipes file made by \"fujitag scrape\"")
	fset.BoolVar(&f.dryRun, "dry-run", false, "change nothing; write a CSV of the matches and the changes that would be made")
	fset.StringVar(&f.out, "out", "", "CSV file to write (- for standard output; default - with -dry-run, none otherwise)")
	fset.StringVar(&f.write, "write", "embedded", "where to record the recipe: embedded (in the JPEG/HEIF) or sidecar (DSCF1234.JPG.xmp)")
	fset.StringVar(&f.fields, "field", tag.FieldDescription, "fields to write, comma-separated: description, title, keywords")
	fset.BoolVar(&f.descSettings, "description-settings", false, "add a line with the photo's settings to the description")
	fset.BoolVar(&f.noFujitag, "no-fujitag-fields", false, "don't write the fujitag: XMP fields")
	fset.BoolVar(&f.noCleanup, "no-cleanup", false, "don't remove fujitag's information from fields and places not written to")
	fset.BoolVar(&f.force, "force", false, "overwrite a title fujitag didn't write (with -field title)")
	fset.BoolVar(&f.backup, "backup", false, "keep ExifTool's _original copies of changed files")
	fset.StringVar(&f.exiftool, "exiftool", "exiftool", "ExifTool command")
	fset.StringVar(&f.fromJSON, "from-json", "", "with -dry-run: read the photos' tags from this ExifTool JSON file (exiftool -j -n -G1) instead of running ExifTool")
	fset.Float64Var(&f.cfg.Threshold, "threshold", f.cfg.Threshold, "highest score that still counts as a partial match")
	fset.Float64Var(&f.cfg.Gap, "gap", f.cfg.Gap, "how many points the next best recipe must be behind for a partial match")
	if err := fset.Parse(args); err != nil {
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
	rows, targets, counts := plan(m, objs, opt, f.write == "sidecar", f.descSettings, stderr)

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
	if f.write != "embedded" && f.write != "sidecar" {
		return opt, fmt.Errorf("tag: -write must be embedded or sidecar, not %q", f.write)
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
	for _, p := range files {
		all = append(all, existingSidecars(p)...)
	}
	return photo.ReadExifTool(ctx, f.exiftool, cfgPath, tag.ReadTags, all)
}

type row struct {
	file, camera, sim, result, recipe, variant, score, description, note, settings, changes string
}

// plan matches every photo and works out the changes for it and its sidecars.
func plan(m *match.Matcher, objs []map[string]any, opt tag.Options, sidecar, descSettings bool, stderr io.Writer) ([]row, []tag.Target, map[match.Kind]int) {
	byPath := map[string]map[string]any{}
	for _, o := range objs {
		byPath[fileName(o)] = o
	}
	var rows []row
	var targets []tag.Target
	counts := map[match.Kind]int{}
	for _, o := range objs {
		path := fileName(o)
		if !isPhoto(path) {
			continue
		}
		sh, err := photo.Decode(o)
		if err != nil {
			fmt.Fprintln(stderr, "skipped:", err)
			continue
		}
		res := m.Match(sh)
		counts[res.Kind]++
		out := tag.NewOutput(res, sh, version, descSettings)

		kind := tag.JPEG
		if !strings.EqualFold(filepath.Ext(path), ".jpg") && !strings.EqualFold(filepath.Ext(path), ".jpeg") {
			kind = tag.HEIF
		}
		var ts []tag.Target
		add := func(p string, k tag.Kind, want *tag.Output) {
			if want == nil && !opt.Cleanup {
				return
			}
			fields := tag.Fields{Fujitag: map[string]string{}}
			if obj, ok := byPath[p]; ok {
				fields = tag.ReadFields(obj)
			}
			changes, notes := tag.Plan(k, fields, want, opt)
			for _, n := range notes {
				fmt.Fprintf(stderr, "%s: %s\n", p, n)
			}
			if len(changes) > 0 {
				ts = append(ts, tag.Target{Path: p, Kind: k, Changes: changes})
			}
		}
		own := sidecarFor(path, byPath)
		if sidecar {
			add(path, kind, nil)
			add(own, tag.Sidecar, out)
		} else {
			add(path, kind, out)
			if _, ok := byPath[own]; ok {
				add(own, tag.Sidecar, nil)
			}
		}
		for _, s := range rawSidecars(path, byPath) {
			add(s, tag.Sidecar, nil)
		}
		targets = append(targets, ts...)

		r := row{file: path, camera: sh.Model, sim: first(sh.FilmSimulation), result: string(res.Kind),
			description: strings.Join(out.DescLines, " / "), note: match.Note(res, sh),
			settings: match.SettingsText(&sh.Settings), changes: changesText(ts)}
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
	_ = cw.Write([]string{"file", "camera", "film_simulation", "result", "recipe", "variant", "score", "description", "note", "settings", "changes"})
	for _, r := range rows {
		_ = cw.Write([]string{r.file, r.camera, r.sim, r.result, r.recipe, r.variant, r.score, r.description, r.note, r.settings, r.changes})
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return fmt.Errorf("write csv: %w", err)
	}
	return nil
}

// sidecarFor is the photo's own sidecar, DSCF1234.JPG.xmp: the existing one
// in either case, or the name to create.
func sidecarFor(path string, known map[string]map[string]any) string {
	for _, ext := range []string{".xmp", ".XMP"} {
		if _, ok := known[path+ext]; ok {
			return path + ext
		}
	}
	return path + ".xmp"
}

// rawSidecars are existing sidecars that also apply to the RAF
// (DSCF1234.xmp): only ever cleaned.
func rawSidecars(path string, known map[string]map[string]any) []string {
	base := strings.TrimSuffix(path, filepath.Ext(path))
	var out []string
	for _, ext := range []string{".xmp", ".XMP"} {
		if _, ok := known[base+ext]; ok {
			out = append(out, base+ext)
		}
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
	if err != nil {
		return nil, fmt.Errorf("recipes: %w (run \"fujitag scrape\" first)", err)
	}
	var f scrape.File
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return f.Recipes, nil
}

// photoFiles expands folders into the JPEG and HEIF files in them. RAF files
// are never tagged: the camera's look isn't applied to them. Hidden folders
// and macOS "._" files are skipped.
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
			if !d.IsDir() && isPhoto(path) && !strings.HasPrefix(d.Name(), "._") {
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
