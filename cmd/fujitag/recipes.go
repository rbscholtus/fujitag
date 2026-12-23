package main

import (
	"flag"
	"io"
	"path/filepath"

	"github.com/rbscholtus/fujitag/internal/recipe"
)

const recipesHelp = `Usage: fujitag recipes [flags]

Writes all recipes in your recipe list as CSV, one row per variant and one
column per setting, to compare them in a spreadsheet. Reads recipes.json and
makes no requests; "fujitag scrape -offline" rebuilds it from saved pages.

Examples:
  fujitag recipes -out recipes.csv
  fujitag recipes > recipes.csv
`

func cmdRecipes(args []string, stdout io.Writer) error {
	dir, err := dataDir()
	if err != nil {
		return err
	}
	fs := flag.NewFlagSet("recipes", flag.ContinueOnError)
	out := fs.String("out", "-", "CSV `file` to write (- for standard output)")
	recipesPath := fs.String("recipes", filepath.Join(dir, recipesFile), "recipes `file`, made by fujitag scrape")
	if help, err := parseFlags(fs, args, recipesHelp, nil, stdout); help || err != nil {
		return err
	}
	recipes, err := loadRecipes(*recipesPath)
	if err != nil {
		return err
	}
	var records [][]string
	for _, r := range recipes {
		records = append(records, r.TableRows()...)
	}
	return writeCSV(*out, stdout, recipe.TableHeader(), records)
}
