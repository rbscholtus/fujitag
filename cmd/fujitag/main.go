// Command fujitag recognises the Fujifilm film simulation recipe a photo was
// taken with and writes it where photo apps can show it. See README.md and
// docs/usage.md.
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
	"slices"
	"strings"
	"time"

	"github.com/rbscholtus/fujitag/internal/fetch"
	"github.com/rbscholtus/fujitag/internal/recipe"
	"github.com/rbscholtus/fujitag/internal/scrape"
)

// version is set at release time with -ldflags "-X main.version=v1.2.3".
var version = "dev"

const usage = `fujitag: recognise Fujifilm film simulation recipes in your photos.

Usage:
  fujitag scrape [flags]        build recipes.json from Fuji X Weekly
  fujitag parse FILE.html...    show the recipes found in saved article pages
  fujitag tag [flags] PHOTO|DIR...
                                record the recipe of each JPEG/HEIF in its metadata
  fujitag tag -dry-run PHOTO|DIR...
                                change nothing; show matches and changes as CSV
  fujitag version               print the version

Run "fujitag <command> -h" for the flags of a command.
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
		return cmdParse(args[1:], stdout, stderr)
	case "tag", "match":
		return cmdTag(ctx, args[1:], stdout, stderr)
	case "version", "-v", "--version":
		fmt.Fprintln(stdout, "fujitag", version)
		return nil
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return nil
	default:
		fmt.Fprint(stderr, usage)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func cmdScrape(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("scrape", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var listings stringList
	fs.Var(&listings, "listing", "listing page to read article links from (repeatable; default: the X-Trans V and X-Trans IV recipe indexes)")
	extras := fs.String("extra", "extra-urls.txt", "file with more article URLs, one per line, optionally \"URL | Name\" (skipped if missing)")
	skipFile := fs.String("skip", "skip-urls.txt", "file with article URLs never to read, one per line (skipped if missing)")
	cacheDir := fs.String("cache", ".cache/fujixweekly", "directory for saved article pages")
	out := fs.String("out", "recipes.json", "recipes file to write")
	report := fs.String("report", "scrape-report.md", "report file to write")
	refresh := fs.Bool("refresh", false, "fetch articles again even if they are cached")
	offline := fs.Bool("offline", false, "use only cached pages; never fetch")
	limit := fs.Int("limit", 0, "read at most this many articles (0 = all)")
	delay := fs.Duration("delay", 3*time.Second, "minimum time between requests to the site")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if len(listings) == 0 {
		listings = slices.Clone(scrape.DefaultListings)
	}

	var extraList []scrape.Extra
	switch f, err := os.Open(*extras); {
	case err == nil:
		extraList, err = scrape.ParseExtras(f)
		_ = f.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", *extras, err)
		}
	case errors.Is(err, os.ErrNotExist) && !isSet(fs, "extra"):
		// The default file is optional.
	default:
		return fmt.Errorf("extra urls: %w", err)
	}

	var skip []string
	switch f, err := os.Open(*skipFile); {
	case err == nil:
		skipList, err := scrape.ParseExtras(f)
		_ = f.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", *skipFile, err)
		}
		for _, e := range skipList {
			skip = append(skip, e.URL)
		}
	case errors.Is(err, os.ErrNotExist) && !isSet(fs, "skip"):
		// The default file is optional.
	default:
		return fmt.Errorf("skip urls: %w", err)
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
	data, err := res.JSON()
	if err != nil {
		return err
	}
	if err := os.WriteFile(*out, data, 0o600); err != nil {
		return fmt.Errorf("write recipes: %w", err)
	}
	if err := os.WriteFile(*report, []byte(res.Report()), 0o600); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	fmt.Fprintf(stdout, "%d recipes from %d articles → %s (report: %s)\n", len(res.Recipes), len(res.Pages), *out, *report)
	return nil
}

func cmdParse(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("parse", flag.ContinueOnError)
	fs.SetOutput(stderr)
	lines := fs.Bool("lines", false, "print the extracted text lines instead of the recipes")
	if err := fs.Parse(args); err != nil {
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
			found = append(found, parsed{Heading: b.Heading, Sensors: sensors, Recipe: b.Settings})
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
