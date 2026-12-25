// Command fujitag builds a list of Fujifilm film simulation recipes, recognises
// which one a photo was taken with and writes it where photo apps can show it,
// and exports the list for use elsewhere. See README.md and docs/usage.md.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/rbscholtus/fujitag/internal/fetch"
	"github.com/rbscholtus/fujitag/internal/recipe"
	"github.com/rbscholtus/fujitag/internal/scrape"
)

// version is set at release time with -ldflags "-X main.version=v1.2.3".
var version = "dev"

const usage = `fujitag: build a list of Fujifilm film simulation recipes, recognise them in
your photos, and export them.

Usage: fujitag <command> [flags]

Build the recipe list:
  fujitag scrape [flags]        build recipes.json from Fuji X Weekly
  fujitag describe [flags]      let your AI agent add an author, description and tags to each recipe
  fujitag parse FILE.html...    show the recipes found in saved article pages

Recognise and tag photos:
  fujitag tag [flags] PHOTO|DIR...
                                record each photo's recipe in the JPEG/HEIF and the RAF's sidecar
  fujitag tag -dry-run PHOTO|DIR...
                                change nothing; show matches and changes as CSV

Export the recipes:
  fujitag recipes [flags]       all recipes as CSV or text, or for pratik's Film Recipes app

Other:
  fujitag version               print the version

Run "fujitag <command> -h" for help on a command, -help-all for all its flags.
Recipes, article lists and saved pages are kept in ~/.fujitag.
`

const scrapeHelp = `Usage: fujitag scrape [flags]

Builds your recipe list from the recipes published on Fuji X Weekly. Run it
once before "fujitag tag", and again when there are new recipes you use. The
first run reads about 300 articles and takes about 15 minutes; later runs only
fetch what is new.

Everything is kept in ~/.fujitag. Two files there are yours to edit:
  extra-urls.txt   more articles to read, and corrected recipe names
  skip-urls.txt    articles never to read
scrape creates them with a few defaults if they don't exist.

Afterwards your AI agent can add an author, a description and tags to each recipe:
see "fujitag describe -h". Later scrapes keep them.

Examples:
  fujitag scrape -limit 3       try it on three articles first
  fujitag scrape                read all articles
`

const parseHelp = `Usage: fujitag parse [flags] FILE.html...

Shows the recipes found in saved article pages, as JSON. Useful for checking a
page that the scrape report flagged.

Example:
  fujitag parse ~/.fujitag/cache/2023_10_24_kodak-gold-200*.html
`

func main() {
	os.Exit(mainCode())
}

func mainCode() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "fujitag:", err)
		return 1
	}
	return 0
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return errors.New("no command")
	}
	switch args[0] {
	case "scrape":
		return cmdScrape(ctx, args[1:], stdout, stderr)
	case "parse":
		return cmdParse(args[1:], stdout)
	case "recipes":
		return cmdRecipes(args[1:], stdout, stderr)
	case "describe":
		return cmdDescribe(args[1:], os.Stdin, stdout)
	case "tag", "match":
		return cmdTag(ctx, args[1:], stdout, stderr)
	case "version", "-v", "--version":
		fmt.Fprintln(stdout, "fujitag", version)
		return nil
	case "help", "-h", "--help":
		if args[0] == "help" && len(args) > 1 {
			return run(ctx, []string{args[1], "-h"}, stdout, stderr)
		}
		fmt.Fprint(stdout, usage)
		return nil
	default:
		fmt.Fprint(stderr, usage)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func cmdScrape(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	dir, err := dataDir()
	if err != nil {
		return err
	}
	fs := flag.NewFlagSet("scrape", flag.ContinueOnError)
	var listings stringList
	fs.Var(&listings, "listing", "listing page `URL` to read article links from (repeatable; default: the X-Trans V and X-Trans IV recipe indexes)")
	extras := fs.String("extra", filepath.Join(dir, "extra-urls.txt"), "`file` with more article URLs, one per line, optionally \"URL | Name\"")
	skipFile := fs.String("skip", filepath.Join(dir, "skip-urls.txt"), "`file` with article URLs never to read, one per line")
	cacheDir := fs.String("cache", filepath.Join(dir, "cache"), "`folder` for saved article pages")
	out := fs.String("out", filepath.Join(dir, recipesFile), "recipes `file` to write")
	report := fs.String("report", filepath.Join(dir, "scrape-report.md"), "report `file` to write")
	refresh := fs.Bool("refresh", false, "fetch articles again even if they are cached")
	offline := fs.Bool("offline", false, "use only cached pages; never fetch")
	limit := fs.Int("limit", 0, "read at most `N` articles (0 = all)")
	delay := fs.Duration("delay", 3*time.Second, "minimum time between requests to the site")
	if help, err := parseFlags(fs, args, scrapeHelp, []string{"limit", "refresh", "listing", "delay"}, stdout); help || err != nil {
		return err
	}
	if len(listings) == 0 {
		listings = slices.Clone(scrape.DefaultListings)
	}

	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("data folder: %w", err)
	}
	extraList, err := articleList(*extras, scrape.DefaultExtras, isSet(fs, "extra"), stderr)
	if err != nil {
		return err
	}
	skipList, err := articleList(*skipFile, scrape.DefaultSkip, isSet(fs, "skip"), stderr)
	if err != nil {
		return err
	}
	skip := make([]string, 0, len(skipList))
	for _, e := range skipList {
		skip = append(skip, e.URL)
	}

	// Before fetching: a recipe list that can't be read may hold details that
	// writing a new one would lose.
	if _, err := existingDetails(*out); err != nil {
		return err
	}

	res, err := scrape.Run(ctx, scrape.Options{
		Listings: listings,
		Extras:   extraList,
		Skip:     skip,
		CacheDir: *cacheDir,
		Refresh:  *refresh,
		Offline:  *offline,
		Limit:    *limit,
		Client:   fetch.New(fetch.Options{Delay: *delay}),
		Logf: func(format string, a ...any) {
			fmt.Fprintf(stderr, format+"\n", a...)
		},
	})
	if err != nil {
		return err
	}
	details, err := existingDetails(*out) // again: describe may have added some meanwhile
	if err != nil {
		return err
	}
	file := res.File(details)
	data, err := file.JSON()
	if err != nil {
		return err
	}
	if err := replaceFile(*out, data); err != nil {
		return err
	}
	if err := os.WriteFile(*report, []byte(res.Report()), 0o600); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	fmt.Fprintf(stdout, "%d recipes from %d articles → %s (report: %s)\n", len(res.Recipes), len(res.Pages), *out, *report)
	if n := len(file.Undescribed()); n > 0 {
		fmt.Fprint(stdout, describeHint(n, describeCommand(fs)))
	}
	return nil
}

// existingDetails reads the details in a recipes.json that a scrape is about
// to replace; none if there is no such file.
func existingDetails(path string) ([]scrape.Detail, error) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	f, err := loadRecipesFile(path)
	if err != nil {
		return nil, fmt.Errorf("the recipe list can't be read, and replacing it would lose its authors and descriptions; repair, move or delete it first: %w", err)
	}
	return f.Details, nil
}

func cmdParse(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("parse", flag.ContinueOnError)
	lines := fs.Bool("lines", false, "print the extracted text lines instead of the recipes")
	if help, err := parseFlags(fs, args, parseHelp, nil, stdout); help || err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return errors.New("parse: give one or more saved .html files")
	}
	for _, path := range fs.Args() {
		body, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read: %w", err)
		}
		art, err := scrape.ParseArticle(body)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if *lines {
			fmt.Fprintf(stdout, "# %s\n%s\n", art.Title, strings.Join(art.Lines, "\n"))
			continue
		}
		type parsed struct {
			Heading string           `json:"heading,omitempty"`
			Sensors []string         `json:"sensors,omitempty"`
			Recipe  *recipe.Settings `json:"settings"`
		}
		var found []parsed
		for _, b := range recipe.ParseLines(art.Lines) {
			sensors := recipe.SensorsIn(art.Title)
			if len(b.Sensors) > 0 {
				sensors = b.Sensors
			}
			var named []string
			for _, ps := range b.PerSensor { // a setting given per sensor
				found = append(found, parsed{Heading: b.Heading, Sensors: ps.Sensors, Recipe: ps.Settings})
				named = append(named, ps.Sensors...)
			}
			rest := slices.DeleteFunc(slices.Clone(sensors), func(s string) bool { return slices.Contains(named, s) })
			if len(b.PerSensor) == 0 || len(rest) > 0 {
				found = append(found, parsed{Heading: b.Heading, Sensors: rest, Recipe: b.Settings})
			}
		}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(map[string]any{"file": path, "title": art.Title, "name": scrape.CleanName(art.Title), "recipes": found}); err != nil {
			return fmt.Errorf("encode: %w", err)
		}
	}
	return nil
}

type stringList []string

func (s *stringList) String() string     { return strings.Join(*s, ",") }
func (s *stringList) Set(v string) error { *s = append(*s, v); return nil }

func isSet(fs *flag.FlagSet, name string) bool {
	set := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == name {
			set = true
		}
	})
	return set
}
