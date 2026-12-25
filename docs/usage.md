# Usage

## Contents
- [Contents](#contents)
- [Install](#install)
- [Where fujitag keeps its files](#where-fujitag-keeps-its-files)
- [fujitag scrape](#fujitag-scrape)
- [fujitag parse](#fujitag-parse)
- [fujitag describe](#fujitag-describe)
- [fujitag recipes](#fujitag-recipes)
- [fujitag tag](#fujitag-tag)
- [fujitag version](#fujitag-version)
- [Development](#development)

## Install

On a Mac (Apple silicon or Intel), copy the install command from the top of the [release](https://github.com/rbscholtus/fujitag/releases) you want and paste it into Terminal. It looks like this, with the version filled in, and puts `fujitag` in the current folder:

```sh
VERSION=v0.1.0-rc.1
curl -fL "https://github.com/rbscholtus/fujitag/releases/download/$VERSION/fujitag-$VERSION-darwin-$(uname -m | sed s/x86_64/amd64/).tar.gz" | tar xz --strip-components 1 '*/fujitag'
```

You can also download the package with a browser (`darwin-arm64` for Apple silicon, `darwin-amd64` for Intel). macOS then says it can't verify fujitag, because the program isn't signed with an Apple developer account. Run this once in the unpacked folder:

```sh
xattr -d com.apple.quarantine fujitag
```

fujitag uses [ExifTool](https://exiftool.org) to read and write metadata:

```sh
brew install exiftool
```

You can keep `fujitag` anywhere. To run it without typing its folder, move it to a folder on your `PATH`:

```sh
sudo mkdir -p /usr/local/bin && sudo mv fujitag /usr/local/bin/
```

`fujitag <command> -h` explains a command, with examples and the flags you are most likely to need. `fujitag <command> -help-all` shows all its flags; they are also in the tables below.

## Where fujitag keeps its files

In `~/.fujitag`, whatever folder you run it from:

| File | |
|---|---|
| `recipes.json` | the recipe list, made by `fujitag scrape` |
| `scrape-report.md` | the report of the last scrape |
| `extra-urls.txt` | yours to edit: more articles to read, and corrected recipe names |
| `skip-urls.txt` | yours to edit: articles never to read |
| `cache/` | saved article pages |

`fujitag scrape` creates the two lists with a few defaults if they aren't there, and never changes them after that. Empty a list to turn it off; delete it to get the defaults back at the next scrape. New defaults in a later release therefore don't reach a list you already have.

To use other places, see the flags below.

## fujitag scrape

Builds `recipes.json` from Fuji X Weekly. Run it once, and again when new recipes you use have been published.

```sh
fujitag scrape -limit 3       # try it on three articles first
fujitag scrape                # all of them (~300 articles, about 15 minutes the first time)
```

What it does:

1. Reads the listing pages for article links (default: the [X-Trans V](https://fujixweekly.com/fujifilm-x-trans-v-recipes/) and [X-Trans IV](https://fujixweekly.com/fujifilm-x-trans-iv-recipes/) recipe indexes, because many photos on newer cameras are taken with X-Trans IV recipes too).
2. Adds the articles in `extra-urls.txt`: recipes you use that aren't on a listing. One URL per line, optionally `URL | Recipe name`; for an article that *is* on a listing, the name replaces the article's, which is how spelling mistakes in titles are fixed (the defaults have "Kodak Porta 160" → "Kodak Portra 160"). Leaves out the articles in `skip-urls.txt` (same format), for recipes you don't want recognised; the defaults are the "Can AI Make a Fujifilm Recipe?" article, the two 14-recipe overviews and three old double-exposure recipes.
3. Fetches each article politely: it checks robots.txt, waits 3 seconds between requests, and keeps every page in `~/.fujitag/cache/`. Later runs read the cache; only the listings are fetched again.
4. Parses the settings block of each article ("Film Simulation: Classic Chrome", "Highlight: -1.5", ...), works out which sensors each one is for, and merges versions of the same recipe into one recipe with variants. See [recipes.md](recipes.md).
5. Writes `recipes.json` and `scrape-report.md` in `~/.fujitag`. Authors and descriptions added earlier (see [fujitag describe](#fujitag-describe)) are kept, also with `-limit`; if the existing `recipes.json` can't be read, scrape stops rather than lose them.
6. If recipes have no author, description or tags yet, ends with a prompt to paste into your AI agent.

Check the report after every scrape. It lists failed articles, articles without a recipe, articles with several recipes (check their names), recipes with several variants (check that they really are the same recipe), setting lines that couldn't be read, recipes with alternatives, recipes missing core settings (older recipes that only lack FX Blue, Clarity or grain size, which older cameras don't have, are counted rather than listed), different recipes with identical settings, the number of recipes per film simulation and per sensor, and a table of all recipes (name, film simulation, sensors, article links).

| Flag | Default | |
|---|---|---|
| `-listing URL` | the X-Trans V and IV listings | listing page to read; repeat for several (replaces the defaults) |
| `-extra FILE` | `~/.fujitag/extra-urls.txt` | more articles and name corrections; the default file is created if missing |
| `-skip FILE` | `~/.fujitag/skip-urls.txt` | articles never to read; the default file is created if missing |
| `-cache DIR` | `~/.fujitag/cache` | saved pages |
| `-out FILE` | `~/.fujitag/recipes.json` | |
| `-report FILE` | `~/.fujitag/scrape-report.md` | |
| `-refresh` | off | fetch articles again even if cached |
| `-offline` | off | use only the cache, never fetch |
| `-limit N` | 0 (all) | read at most N articles |
| `-delay D` | `3s` | minimum time between requests |

The scraped recipes and saved pages are for your own use. Don't publish them: the recipes are Fuji X Weekly's work, and the site is funded by its app and supporters.

## fujitag parse

Shows what the parser finds in saved pages, for checking a page the report flagged:

```sh
fujitag parse ~/.fujitag/cache/2023_10_24_kodak-gold-200-fujifilm-x-t5-x-trans-v-film-simulation-recipe.html
fujitag parse -lines FILE.html    # the text lines the parser sees
```

## fujitag describe

Lets your own AI agent (Claude Code, Codex, ...) add the author of each recipe, a short description of its look, and tags for when it suits and how it looks, from the saved articles. Optional; the pratik export shows them. Paste this into the agent:

```
Run "fujitag describe" and follow its instructions until no recipes are left.
```

If `fujitag` isn't on your `PATH`, copy the prompt that `fujitag scrape` ends with: it has the full path.

`fujitag describe` prints instructions for the agent and the next 20 recipes without details or without tags, each with its saved page (and the author and description it already has). The agent reads the pages with `fujitag parse -lines`, writes its answers to a JSON file and saves them:

```sh
fujitag describe                        # instructions and the next 20 recipes
fujitag describe -import details.json   # check the answers and save them in recipes.json
```

An import is checked first and saved completely or not at all. Every entry needs the `url` and `name` of a recipe in the list, an `author` (at most 80 characters), a `description` (at most 300), without line breaks, and 1 to 4 `tags` from the list below, most fitting first (case doesn't matter). For a recipe that already has an author and description, an entry with only `tags` keeps them: that is how recipes described before tags existed get theirs, by running `fujitag describe` again.

The tags (`recipe.Tags`; see [decisions.md](decisions.md) D26). `daylight`, `indoor`, `night`, `portrait` and `vintage` are the filter chips in Film Recipes:

| Group | Tag | For |
|---|---|---|
| Light | `daylight` | sunny, bright days |
| | `overcast` | cloudy, grey or rainy days |
| | `sunset` | golden hour, late afternoon |
| | `indoor` | artificial, tungsten or mixed light |
| | `night` | night, low light, neon |
| Subject | `portrait` | people, skin tones |
| | `landscape` | nature, scenery |
| | `street` | urban, city |
| | `everyday` | versatile, works in most light |
| Look | `warm` | a warm cast |
| | `cool` | a cool or blue cast |
| | `vivid` | saturated, punchy colour |
| | `soft` | muted, pastel, faded or low contrast |
| | `contrast` | contrasty, dramatic |
| | `vintage` | nostalgic, old film, expired stock |
| | `cinematic` | motion-picture film looks |
 To correct an entry, import it again: it replaces the earlier one. The settings are never changed. fujitag itself makes no requests; your agent does send the article text to its AI provider.

| Flag | Default | |
|---|---|---|
| `-import FILE` | | the agent's answers to save (`-` for standard input) |
| `-limit N` | 20 | list at most N recipes (0 = all) |
| `-recipes FILE` | `~/.fujitag/recipes.json` | made by `fujitag scrape` |
| `-cache DIR` | `~/.fujitag/cache` | saved pages |

## fujitag recipes

Writes all recipes in `recipes.json`, one entry per variant (a recipe with an X-Trans V and an X-Trans IV version gives two): as CSV, to compare them in a spreadsheet; as text; or for pratik's [Film Recipes](https://pratik2358.github.io/fuji-recipes/) web app, which writes a recipe to a camera's custom setting over USB. It makes no requests; if `recipes.json` is out of date, `fujitag scrape -offline` rebuilds it from the saved pages.

```sh
fujitag recipes -out recipes.csv
fujitag recipes -format text -out recipes.txt
fujitag recipes -format pratik -out film-recipes.js
fujitag recipes -format text -sensor "X-Trans V"
```

| Flag | Default | |
|---|---|---|
| `-out FILE` | `-` | file to write (`-` for standard output) |
| `-format FORMAT` | `csv` | `csv`, `text` or `pratik` |
| `-sensor SENSORS` | all; for `pratik` the recipes that work on X-Trans V (below) | only variants for these sensors, separated by commas (`X-Trans V`, `X-Trans IV`, `X-Trans III`, ...; case and spaces don't matter) |
| `-recipes FILE` | `~/.fujitag/recipes.json` | made by `fujitag scrape` |

When more than one variant of a recipe is written, each name gets the variant's sensors, and the article's year if those are the same too: `Kodachrome 64 (X-Trans V)`, `Kodachrome 64 (X-Trans IV, 2020)`, `Kodachrome 64 (X-Trans IV, 2019)`. CSV rows keep the plain recipe name, with the sensors in their own column.

**CSV.** Columns: `Recipe`, `Sensors`, `Film Simulation`, `Dynamic Range`, `D-Range Priority`, `Grain Roughness`, `Grain Size`, `Color Chrome Effect`, `Color Chrome FX Blue`, `White Balance`, `Kelvin`, `WB Red`, `WB Blue`, `Highlight`, `Shadow`, `Color`, `Sharpness`, `High ISO NR`, `Clarity`, `Mono Warm/Cool`, `Mono Magenta/Green`, `ISO`, `Exposure Compensation`, `URL`. Numbers have no `+` sign (`3`, `-1.5`), so spreadsheets sort them as numbers; dynamic range is `100`, `200`, `400` or `Auto`. A setting the recipe doesn't give is empty, and alternatives are joined with ` or ` (`Off or Weak`). Rows are in the order of `recipes.json`: by name, newest sensor first.

**Text.** A block of `Label: value` lines per variant, as published, with a blank line between blocks:

```
Name: Kodak Tri-X 400
Sensors: X-Trans IV
Film Simulation: Acros (or Acros+Ye, Acros+R, Acros+G)
Dynamic Range: DR200
Grain Effect: Strong, Large
...
ISO: ISO 1600 - 12800
Exposure Compensation: +1/3 to +1 (typically)
URL: https://fujixweekly.com/2020/06/18/fujifilm-x100v-film-simulation-recipe-kodak-tri-x-400/
```

Alternatives follow the first value in brackets, `(or ...)`. One block can be pasted into Film Recipes' **Paste recipe** box, which reads one recipe at a time and skips the `Sensors` and `URL` lines (and `D-Range Priority`, which it doesn't have). fujitag's own parser reads the blocks too.

**pratik.** A JavaScript snippet that adds all recipes to **My recipes** in Film Recipes at once. To import:

1. Open https://pratik2358.github.io/fuji-recipes/ in Chrome (or another desktop browser).
2. Open the console: View → Developer → JavaScript Console (⌥⌘J).
3. Paste the contents of `film-recipes.js` and press Enter. The first time, Chrome asks you to type `allow pasting` and paste again.
4. The page reloads with the recipes under **My recipes**.

What the import does with recipes that are already there:

- **Same name in My recipes:** replaced, whether it came from an earlier fujitag import or you made it yourself. Names are compared ignoring case, curly or straight quotes, dashes and extra spaces ("Reggie's  portra" = "Reggie’s Portra"). The console lists the recipes of yours it replaced.
- **Built into the app:** pratik's app always shows its own recipes (35 popular Fuji X Weekly recipes and 20 of his own), and an import can't hide them. A recipe of ours with the same name and exactly the same settings is skipped, so it isn't listed twice. If any setting differs (Reggie’s Portra: ours is adapted for X-Trans V), both are shown. ISO and exposure don't count: the camera doesn't store them.
- **Earlier fujitag imports** that aren't in the new export are removed. Your other recipes are kept.

Before it changes anything, the snippet saves My recipes as they were. To undo the last import, paste this into the console:

```js
localStorage.setItem('fr.mine', localStorage.getItem('fujitag.backup')); location.reload()
```

An imported recipe you edit keeps its name, so the next import replaces your changes: give the edited recipe a name of its own (or use **Duplicate**, which adds "copy"). Delete an imported recipe and it comes back with the next import.

Without `-sensor`, the pratik export has the recipes that work on an X-Trans V camera, one entry per recipe where possible:

- a recipe's X-Trans V versions, when it has any (its X-Trans IV versions are then left out);
- otherwise its X-Trans IV versions that work on X-Trans V as published (any film simulation but the four below);
- and those adapted for X-Trans V (next paragraph).

Left out are X-Trans IV recipes with Classic Chrome, Classic Negative, Eterna or Eterna Bleach Bypass and Color Chrome FX Blue Off or not given (recipes for the X-T30 and X-T3, which have no FX Blue): blue renders deeper on X-Trans V with those, and FX Blue can't go lower than Off. Older sensors' recipes are left out too. With `-sensor`, the export has exactly the variants for those sensors instead. The recipes are stored in your browser only (its `localStorage`), so each browser needs its own import.

The app holds one value per setting, so each setting gets the recipe's first value; alternatives and D-Range Priority are named in the recipe's description. The app's credit line links to the article. Because the app writes to X-Trans V cameras too, an X-Trans IV variant gets the X-Trans V adaptation that matching uses (Color Chrome FX Blue one step lower for Classic Chrome, Classic Negative, Eterna and Eterna Bleach Bypass when the recipe has no X-Trans V version; see [matching.md](matching.md)), and its description says so. CSV and text are written as published.

After [fujitag describe](#fujitag-describe), the app also shows each recipe's author ("by ..." on its card, and in the credit line), its description and its tags, all of which its search finds. The tags come right after `color` or `bw`, so the card shows them, and the app's Daylight, Indoor, Night, Portrait and Vintage filters find the recipes with those tags. There is no `fujitag` tag: **My recipes** shows the imports. The description is then followed only by the notes that matter when using the recipe: adapted for X-Trans V, D-Range Priority, alternatives. To update recipes you imported before, export and import again. fujitag says how many exported recipes have no author, description or tags.

Other tools that write recipes to a camera are compared in [camera-transfer.md](camera-transfer.md#tools-and-libraries).

Like `recipes.json`, every export is for your own use: don't publish it.

## fujitag tag

Finds the recipe each photo was taken with and records it as title, description and keywords (see [requirements.md](requirements.md) for what goes where). Folders are searched recursively; hidden folders and macOS `._` files are skipped. A RAW+JPEG pair is matched once, on the JPEG; a RAF on its own on the RAF. RAF files are read but never written: a RAF gets the recipe in its sidecar `DSCF1234.RAF.xmp` (in FastRawViewer, set *Preferences → XMP → XMP files naming scheme* to `Filename.ext.xmp`). A `DSCF1234.xmp` from earlier versions is renamed to that, keeping your ratings and labels, because Apple Photos on macOS 27.3 won't import a RAW+JPEG pair with it next to it; if `DSCF1234.RAF.xmp` already exists, you get a warning to merge them by hand. A sidecar that is left empty after fujitag removes its parts is deleted (the CSV says `delete (empty)`). ExifTool runs once to read and once to write. Files that already have the right values are left alone, also after updating fujitag, so re-running is quick and safe. `fujitag match` is the same command.

Try it with `-dry-run` first: it changes nothing and writes a CSV of what it found and what it would change.

```sh
fujitag tag -dry-run -out matches.csv ~/Pictures/2026-12-12
fujitag tag ~/Pictures/2026-12-12                          # in the JPGs, and DSCF1234.RAF.xmp for each RAF
fujitag tag -write jpeg ~/Pictures/2026-12-12              # only in the JPGs
fujitag tag -write sidecar ~/Pictures/2026-12-12           # only in sidecars
fujitag tag -field title,keywords ~/Pictures/2026-12-12    # no description
fujitag tag -dry-run -from-json photos.json                # tags saved with exiftool -j -n -G1
```

| Flag | Default | |
|---|---|---|
| `-dry-run` | | change nothing; write the CSV (to standard output unless `-out` is given) |
| `-out` | | CSV file (`-` for standard output); also works without `-dry-run` |
| `-write` | `both` | `both`: in the JPEG/HEIF, and in `DSCF1234.RAF.xmp` when there is a RAF; `jpeg`: only in the JPEG/HEIF; `sidecar`: only in sidecars, `DSCF1234.RAF.xmp`, or `DSCF1234.JPG.xmp` for a JPEG/HEIF without a RAF |
| `-field` | `title,description,keywords` | comma-separated, any of `title`, `description`, `keywords` |
| `-no-fujitag-fields` | off | don't write the `fujitag:` XMP fields |
| `-no-cleanup` | off | don't remove fujitag's information from other fields and places |
| `-force` | off | overwrite a title fujitag didn't write |
| `-backup` | off | keep ExifTool's `_original` copies |
| `-recipes` | `~/.fujitag/recipes.json` | made by `fujitag scrape` |
| `-exiftool` | `exiftool` | ExifTool command |
| `-from-json` | | with `-dry-run`: read ExifTool JSON instead of running ExifTool |
| `-threshold` | `2` | highest score that still counts as a partial match |
| `-gap` | `1` | how far the next best recipe must be behind for a partial match |

The CSV has one row per shot (`DSCF0001.JPG + .RAF` for a pair): `file`, `camera`, `film_simulation`, `result` (`exact`, `partial`, `none`), `recipe`, `variant`, `score`, `title`, `description` (fujitag's lines in the description, joined with ` / `), `note`, `settings` and `changes`. The note says when a photo was taken in HDR mode, when the recipe was adapted for X-Trans V or doesn't specify every setting the camera has, or which recipe a photo is close to apart from its film simulation (a C slot used with another film simulation). Notes are never written to photos. `changes` lists, per file, the fields that would change (`DSCF0001.JPG: Description Caption-Abstract fujitag(8)`; `-Title` means removed; `DSCF0001.xmp → DSCF0001.RAF.xmp:` means the sidecar is renamed). A locked file is listed as `locked, skipped`. In a dry run, a summary goes to standard error.

After writing, fujitag lists every file it changed, then a summary (on standard error when the CSV goes to standard output):

```
updated DSCF0031.JPG
created DSCF0031.RAF.xmp
renamed DSCF0032.xmp → DSCF0032.RAF.xmp
deleted DSCF0032.JPG.xmp
1 exact, 1 partial, 0 without recipe; files: 1 updated, 1 created, 1 renamed, 1 deleted
```

A file that can't be written is reported on standard error with ExifTool's reason (`failed  DSCF0033.JPG: ...`). The other files are still written, and fujitag ends with an error.

Files locked in macOS are skipped, with a message (`DSCF0939.JPG: locked, skipped`), and don't count as an error. A photo is locked by *Locked* in Finder's Info window; one you protected in the camera is probably locked too once it's copied from the card. fujitag never unlocks a file. To have it tagged, unlock it in Finder or with `chflags nouchg DSCF0939.JPG`, and run fujitag again. A locked RAF doesn't matter: only its sidecar is written.

## fujitag version

Prints the version. Release binaries have the version of their git tag; a binary you build yourself says `dev`.

## Development

```sh
go test ./...
golangci-lint run ./...
go run ./cmd/fujitag scrape -limit 3
```

The test that writes metadata needs ExifTool: it is skipped without it, but fails in CI. Every push is tested on Linux; macOS is tested weekly and before every release, because GitHub's macOS runners can be unavailable for a long time.

Releases: push a tag `vX.Y.Z`; the release workflow runs the tests on Linux and macOS, builds the macOS (and Linux) binaries and attaches them to a GitHub release (if the macOS test found no runner, run the failed job again), with the install instructions from `.github/release-notes.md` above the list of changes. A tag with a `-`, such as `v0.1.0-rc.1`, becomes a pre-release. If the default article lists (`internal/scrape/*-urls.txt`) changed, say so in the release notes: existing users keep their own lists.
