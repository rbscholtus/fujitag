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
fujitag scrape                # all of them (~300 articles, about 15 minutes the first time)
```

What it does:

1. Reads the listing pages for article links (default: the [X-Trans V](https://fujixweekly.com/fujifilm-x-trans-v-recipes/) and [X-Trans IV](https://fujixweekly.com/fujifilm-x-trans-iv-recipes/) recipe indexes, because many photos on newer cameras are taken with X-Trans IV recipes too).
2. Adds the articles in `extra-urls.txt`: recipes you use that aren't on a listing. One URL per line, optionally `URL | Recipe name`; for an article that *is* on a listing, the name replaces the article's, which is how spelling mistakes in titles are fixed (it ships with "Kodak Porta 160" → "Kodak Portra 160"). Leaves out the articles in `skip-urls.txt` (same format), for recipes you don't want recognised; it ships with the "Can AI Make a Fujifilm Recipe?" article, the two 14-recipe overviews and three old double-exposure recipes.
3. Fetches each article politely: it checks robots.txt, waits 3 seconds between requests, and keeps every page in `.cache/fujixweekly/`. Later runs read the cache; only the listings are fetched again.
4. Parses the settings block of each article ("Film Simulation: Classic Chrome", "Highlight: -1.5", ...), works out which sensors each one is for, and merges versions of the same recipe into one recipe with variants. See [recipes.md](recipes.md).
5. Writes `recipes.json` and `scrape-report.md`.

Check the report after every scrape. It lists failed articles, articles without a recipe, articles with several recipes (check their names), recipes with several variants (check that they really are the same recipe), setting lines that couldn't be read, recipes with alternatives, recipes missing core settings (older recipes that only lack FX Blue, Clarity or grain size, which older cameras don't have, are counted rather than listed), different recipes with identical settings, the number of recipes per film simulation and per sensor, and a table of all recipes (name, film simulation, sensors, article links).

| Flag | Default | |
|---|---|---|
| `-listing URL` | the X-Trans V and IV listings | listing page to read; repeat for several (replaces the defaults) |
| `-extra FILE` | `extra-urls.txt` | more articles and name corrections; skipped if the default file is missing |
| `-skip FILE` | `skip-urls.txt` | articles never to read; skipped if the default file is missing |
| `-cache DIR` | `.cache/fujixweekly` | saved pages |
| `-out FILE` | `recipes.json` | |
| `-report FILE` | `scrape-report.md` | |
| `-refresh` | off | fetch articles again even if cached |
| `-offline` | off | use only the cache, never fetch |
| `-limit N` | 0 (all) | read at most N articles |
| `-delay D` | `3s` | minimum time between requests |

The scraped recipes and saved pages are for your own use. Don't publish them: the recipes are Fuji X Weekly's work, and the site is funded by its app and supporters.

## fujitag parse

Shows what the parser finds in saved pages, for checking a page the report flagged:

```sh
fujitag parse .cache/fujixweekly/2023_10_24_kodak-gold-200-fujifilm-x-t5-x-trans-v-film-simulation-recipe.html
fujitag parse -lines FILE.html    # the text lines the parser sees
```

## fujitag tag

Finds the recipe each photo was taken with and records it as title, description and keywords (see [requirements.md](requirements.md) for what goes where). Folders are searched recursively; hidden folders and macOS `._` files are skipped. A RAW+JPEG pair is matched once, on the JPEG; a RAF on its own on the RAF. RAF files are read but never written: a RAF gets the recipe in the shared sidecar `DSCF1234.xmp`. A sidecar that is left empty after fujitag removes its parts is deleted (the CSV says `delete (empty)`). ExifTool runs once to read and once to write. Files that already have the right values are left alone, so re-running is quick and safe. `fujitag match` is the same command.

Try it with `-dry-run` first: it changes nothing and writes a CSV of what it found and what it would change.

```sh
fujitag tag -dry-run -out matches.csv ~/Pictures/2026-12-12
fujitag tag ~/Pictures/2026-12-12                          # in the JPGs, and DSCF1234.xmp for each RAF
fujitag tag -write jpeg ~/Pictures/2026-12-12              # only in the JPGs
fujitag tag -write sidecar ~/Pictures/2026-12-12           # only in sidecars
fujitag tag -field title,keywords ~/Pictures/2026-12-12    # no description
fujitag tag -dry-run -from-json photos.json                # tags saved with exiftool -j -n -G1
```

| Flag | Default | |
|---|---|---|
| `-dry-run` | | change nothing; write the CSV (to standard output unless `-out` is given) |
| `-out` | | CSV file (`-` for standard output); also works without `-dry-run` |
| `-write` | `both` | `both`: in the JPEG/HEIF, and in `DSCF1234.xmp` when there is a RAF; `jpeg`: only in the JPEG/HEIF; `sidecar`: only in the shared sidecar `DSCF1234.xmp` |
| `-field` | `title,description,keywords` | comma-separated, any of `title`, `description`, `keywords` |
| `-no-fujitag-fields` | off | don't write the `fujitag:` XMP fields |
| `-no-cleanup` | off | don't remove fujitag's information from other fields and places |
| `-force` | off | overwrite a title fujitag didn't write |
| `-backup` | off | keep ExifTool's `_original` copies |
| `-recipes` | `recipes.json` | made by `fujitag scrape` |
| `-exiftool` | `exiftool` | ExifTool command |
| `-from-json` | | with `-dry-run`: read ExifTool JSON instead of running ExifTool |
| `-threshold` | `2` | highest score that still counts as a partial match |
| `-gap` | `1` | how far the next best recipe must be behind for a partial match |

The CSV has one row per shot (`DSCF0001.JPG + .RAF` for a pair): `file`, `camera`, `film_simulation`, `result` (`exact`, `partial`, `none`), `recipe`, `variant`, `score`, `title`, `description` (fujitag's description lines, joined with ` / `), `note`, `settings` and `changes`. The note says when a photo was taken in HDR mode, when the recipe was adapted for X-Trans V or doesn't specify every setting the camera has, or which recipe a photo is close to apart from its film simulation (a C slot used with another film simulation). Notes are never written to photos. `changes` lists, per file, the fields that would change (`DSCF0001.JPG: Description Caption-Abstract fujitag(8)`; `-Title` means removed). A summary goes to standard error.

## fujitag version

Prints the version.

## Development

```sh
go test ./...
golangci-lint run ./...
go run ./cmd/fujitag scrape --limit 3
```

Releases: push a tag `vX.Y.Z`; the release workflow builds the macOS (and Linux) binaries and attaches them to a GitHub release.
