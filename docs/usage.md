# Usage

## Install

Download the binary for your Mac from the [latest release](https://github.com/rbscholtus/fujitag/releases/latest) (`darwin-arm64` for Apple silicon, `darwin-amd64` for Intel), unpack it and put it somewhere on your `PATH`, or next to your photos.

The binary isn't signed, so macOS quarantines it after downloading. Clear that once:

```sh
xattr -d com.apple.quarantine fujitag
```

fujitag uses [ExifTool](https://exiftool.org) to read and write metadata (from phase B on):

```sh
brew install exiftool
```

## fujitag scrape

Builds `recipes.json` from Fuji X Weekly. Run it once, and again when new recipes you use have been published.

```sh
fujitag scrape --limit 3      # try it on three articles first
fujitag scrape                # all of them (~90 articles, about 5 minutes)
```

What it does:

1. Reads the listing page (default: the [X-Trans V recipes](https://fujixweekly.com/fujifilm-x-trans-v-recipes/)) for article links.
2. Adds the articles in `extra-urls.txt`: recipes you use that aren't on the listing, typically older X-Trans IV recipes. One URL per line, optionally `URL | Recipe name`.
3. Fetches each article politely: it checks robots.txt, waits 3 seconds between requests, and keeps every page in `.cache/fujixweekly/`. Later runs read the cache; only the listing is fetched again.
4. Parses the settings block of each article ("Film Simulation: Classic Chrome", "Highlight: -1.5", ...). See [recipes.md](recipes.md).
5. Writes `recipes.json` and `scrape-report.md`.

Check the report after every scrape. It lists failed articles, articles without a recipe, articles with several recipes (check their names), versions for other sensors that were skipped, setting lines that couldn't be read, recipes with alternatives, recipes missing core settings, recipes with identical settings, the number of recipes per film simulation, and a table of all recipes found (name, film simulation, source, article link).

| Flag | Default | |
|---|---|---|
| `-listing URL` | the X-Trans V listing | listing page to read; repeat for several |
| `-extra FILE` | `extra-urls.txt` | more articles; skipped if the default file is missing |
| `-cache DIR` | `.cache/fujixweekly` | saved pages |
| `-out FILE` | `recipes.json` | |
| `-report FILE` | `scrape-report.md` | |
| `-refresh` | off | fetch articles again even if cached |
| `-offline` | off | use only the cache, never fetch |
| `-limit N` | 0 (all) | read at most N articles |
| `-delay D` | `3s` | minimum time between requests |
| `-sensor S` | `X-Trans V` | on articles that give a recipe in versions for several sensors ("Vibrant Arizona (X-Trans V)" and "(X-Trans IV)"), keep only this one; `""` keeps all |

The scraped recipes and saved pages are for your own use. Don't publish them: the recipes are Fuji X Weekly's work, and the site is funded by its app and supporters.

## fujitag parse

Shows what the parser finds in saved pages, for checking a page the report flagged:

```sh
fujitag parse .cache/fujixweekly/2023_10_24_kodak-gold-200-fujifilm-x-t5-x-trans-v-film-simulation-recipe.html
fujitag parse -lines FILE.html    # the text lines the parser sees
```

## fujitag version

Prints the version.

## Development

```sh
go test ./...
golangci-lint run ./...
go run ./cmd/fujitag scrape --limit 3
```

Releases: push a tag `vX.Y.Z`; the release workflow builds the macOS (and Linux) binaries and attaches them to a GitHub release.
