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
	"strconv"
	"strings"

	"github.com/rbscholtus/fujitag/internal/match"
	"github.com/rbscholtus/fujitag/internal/photo"
	"github.com/rbscholtus/fujitag/internal/recipe"
	"github.com/rbscholtus/fujitag/internal/scrape"
)

func cmdMatch(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	fset := flag.NewFlagSet("match", flag.ContinueOnError)
	fset.SetOutput(stderr)
	recipesFile := fset.String("recipes", "recipes.json", "recipes file made by \"fujitag scrape\"")
	dryRun := fset.Bool("dry-run", false, "only report the matches as CSV; write nothing to the photos")
	out := fset.String("out", "-", "CSV file to write (- for standard output)")
	exiftool := fset.String("exiftool", "exiftool", "ExifTool command")
	fromJSON := fset.String("from-json", "", "read the photos' tags from this ExifTool JSON file (exiftool -j -n -G1) instead of running ExifTool")
	cfg := match.Default
	fset.Float64Var(&cfg.Threshold, "threshold", cfg.Threshold, "highest score that still counts as a partial match")
	fset.Float64Var(&cfg.Gap, "gap", cfg.Gap, "how many points the next best recipe must be behind for a partial match")
	if err := fset.Parse(args); err != nil {
		return err
	}
	if !*dryRun {
		return errors.New("match: writing to photos isn't built yet; use -dry-run")
	}
	if (fset.NArg() == 0) == (*fromJSON == "") {
		return errors.New("match: give photos or folders, or -from-json")
	}

	recipes, err := loadRecipes(*recipesFile)
	if err != nil {
		return err
	}
	var objs []map[string]any
	if *fromJSON != "" {
		f, err := os.Open(*fromJSON)
		if err != nil {
			return fmt.Errorf("match: %w", err)
		}
		objs, err = photo.ParseJSON(f)
		_ = f.Close()
		if err != nil {
			return err
		}
	} else {
		files, err := photoFiles(fset.Args())
		if err != nil {
			return err
		}
		if objs, err = photo.ReadExifTool(ctx, *exiftool, files); err != nil {
			return err
		}
	}

	w := stdout
	if *out != "-" {
		f, err := os.Create(*out)
		if err != nil {
			return fmt.Errorf("match: %w", err)
		}
		defer func() { _ = f.Close() }()
		w = f
	}
	m := &match.Matcher{Recipes: recipes, Config: cfg}
	return writeMatches(w, stderr, m, objs)
}

func writeMatches(w, stderr io.Writer, m *match.Matcher, objs []map[string]any) error {
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"file", "camera", "film_simulation", "result", "recipe", "variant", "score", "description", "note", "settings"})
	counts := map[match.Kind]int{}
	for _, o := range objs {
		if !isPhoto(fileName(o)) {
			continue
		}
		sh, err := photo.Decode(o)
		if err != nil {
			fmt.Fprintln(stderr, "skipped:", err)
			continue
		}
		res := m.Match(sh)
		counts[res.Kind]++
		var name, variant, score string
		if len(res.Matches) > 0 {
			c := res.Matches[0]
			names := make([]string, len(res.Matches))
			for i, x := range res.Matches {
				names[i] = x.Recipe.Name
			}
			name = strings.Join(names, " / ")
			variant = strings.Join(c.Variant.Sensors, ", ")
			score = strconv.FormatFloat(c.Score, 'f', -1, 64)
		}
		_ = cw.Write([]string{
			fileName(o), sh.Model, first(sh.FilmSimulation), string(res.Kind), name, variant, score,
			match.Description(res, sh), match.Note(res, sh), match.SettingsText(&sh.Settings),
		})
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return fmt.Errorf("write csv: %w", err)
	}
	fmt.Fprintf(stderr, "%d exact, %d partial, %d without recipe\n", counts[match.Exact], counts[match.Partial], counts[match.None])
	return nil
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
// are never tagged: the camera's look isn't applied to them.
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
			if !d.IsDir() && isPhoto(path) {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("match: %w", err)
		}
	}
	return files, nil
}

func isPhoto(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".hif", ".heif", ".heic":
		return true
	}
	return false
}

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
