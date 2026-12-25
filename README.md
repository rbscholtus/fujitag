# fujitag

Builds a list of Fujifilm film simulation recipes, recognises which one each of your photos was taken with, and records it where your photo apps show it. You can also export the list to a spreadsheet, or to a web app that writes recipes to your camera.

## Contents

- [Contents](#contents)
- [What it does](#what-it-does)
  - [Build a recipe list](#build-a-recipe-list)
  - [Recognise and tag photos](#recognise-and-tag-photos)
  - [Export the recipes](#export-the-recipes)
- [Documentation](#documentation)
- [Status](#status)
- [Quick start](#quick-start)
- [Existing tools](#existing-tools)
- [Credits](#credits)
- [License](#license)

## What it does

| | Command | Result |
|---|---|---|
| [Build a recipe list](#build-a-recipe-list) | `fujitag scrape`, `fujitag describe` | The recipes published on [Fuji X Weekly](https://fujixweekly.com), as data on your own computer |
| [Recognise and tag photos](#recognise-and-tag-photos) | `fujitag tag` | The recipe's name in your photos' metadata, or in a CSV without changing anything |
| [Export the recipes](#export-the-recipes) | `fujitag recipes` | A spreadsheet, text, or an import for a web app that writes recipes to your camera |

### Build a recipe list

`fujitag scrape` reads the X-Trans V and X-Trans IV recipe articles on Fuji X Weekly, slowly and with every page saved, and turns them into one list with every setting. Versions of a recipe for different sensors are kept as variants of that recipe. A report shows what to check, and you can add articles, skip articles and correct names.

`fujitag describe` (optional) lets your own AI agent, such as Claude Code or Codex, add each recipe's author, a short description of its look and tags such as `night` or `portrait` from the saved articles.

### Recognise and tag photos

Fujifilm cameras record every recipe setting (film simulation, grain, Color Chrome, white balance and shift, tones, clarity …) in the photo's metadata, but not the name you gave the custom setting, nor which C1–C7 slot you used. `fujitag tag` compares those settings with the recipe list and records the result where your photo apps show it:

- **Title**: the file name and the recipe: `DSCF0001 - Kodak Gold 200 (Classic Chrome)` for an exact match; `DSCF0001 - Like Kodak Gold 200 (Classic Chrome)` when one or two settings were changed (for example white balance switched for the scene); `DSCF0001 - Velvia` when no recipe matches
- **Description**: the recipe again (Apple Photos on the iPhone doesn't show titles), for a partial ("Like …") match what differs, and the settings: `Recipe: Kodak Gold 200 (Classic Chrome)` and on the next line `Settings: DR400 · H -1.5 S +0.5 · Color +3 · …`
- **Keywords**: `Recipe: Kodak Gold 200`, `Film Sim: Classic Chrome`

By default it writes into the JPEG and HEIF (`.HIF`) files, where Apple Photos, Finder and Lightroom read it, and into the RAF's sidecar (`DSCF1234.RAF.xmp`), which FastRawViewer shows for a RAW+JPEG pair (set its *XMP files naming scheme* to `Filename.ext.xmp`). A `DSCF1234.xmp` from earlier versions is renamed to that, because Apple Photos on macOS 27.3 won't import a pair with it next to it. RAF files themselves are never modified. Your own titles, descriptions and keywords are kept. The exact match data and the full settings also go into fields of fujitag's own, which you can switch off.

With `-dry-run` it changes nothing and writes a CSV instead: the recipe, how well it matches, and the settings of each photo.

### Export the recipes

`fujitag recipes` writes the recipe list as:

- **CSV**, one column per setting, to compare and filter recipes in a spreadsheet
- **Text**, a block of `Label: value` lines per recipe
- **An import for [Film Recipes](https://pratik2358.github.io/fuji-recipes/)**, pratik's web app that writes a recipe to a camera's custom setting (C1–C7) over USB. By default it holds the recipes that work on X-Trans V cameras, with X-Trans IV recipes adapted where needed.

The recipe list and its exports are for your own use: please don't publish them.

## Documentation

- [Usage](docs/usage.md): install, commands, flags.
- [Requirements](docs/requirements.md): what tagging must do, file types, where to record the recipe (options compared), which apps read what.
- [Matching](docs/matching.md): which settings are compared and what counts as an exact or partial match.
- [Decisions](docs/decisions.md): why it works the way it does, and the alternatives considered.
- [Recipes](docs/recipes.md): how articles are parsed, the recipes.json format and vocabulary.
- [Film stocks](docs/film-stocks.md): a timeline of the films that recipes are named after, 1935 to today.
- [Transferring recipes to a camera](docs/camera-transfer.md): research for a possible separate tool, with a survey of existing tools and libraries. Not part of fujitag.

## Status

Pre-release.

| Phase | | Status |
|---|---|---|
| A | `fujitag scrape`: recipes.json + report from Fuji X Weekly | done |
| B | Settings decoder, matcher, dry-run CSV | done |
| C | Writing title, description, keywords and fujitag fields; RAF sidecars; cleanup | done |
| Recipes | `fujitag recipes`: export as CSV, text and for Film Recipes; `fujitag describe`: authors, descriptions and tags from your AI agent | done |
| Test | 1–2 weeks of real shooting, checked in Apple Photos, FastRawViewer and Finder; docs reviewed. Done with release candidates (`v0.1.0-rc.N`) | in progress, since 2026-12-16 |
| Release | `v0.1.0` on GitHub (macOS binaries), announced to get feedback | after testing |
| D | Apple Photos library updates through `osxphotos` (only needed for photos imported before tagging) | maybe, later |

## Quick start

Install fujitag with the command at the top of the [release page](https://github.com/rbscholtus/fujitag/releases). If you download it with a browser instead, macOS blocks it until you run `xattr -d com.apple.quarantine fujitag` once; see [Usage](docs/usage.md#install).

```sh
brew install exiftool

# Build the recipe list, in ~/.fujitag
fujitag scrape -limit 3                   # try a few articles
fujitag scrape                            # all of them; about 15 minutes the first time

# Recognise and tag photos
fujitag tag -dry-run -out matches.csv ~/Pictures/2026-12-12     # what it would write; changes nothing
fujitag tag ~/Pictures/2026-12-12                                 # write it

# Use the recipes elsewhere (optional)
fujitag describe                          # for your AI agent: add authors, descriptions and tags
fujitag recipes -out recipes.csv          # compare all recipes in a spreadsheet
fujitag recipes -format pratik -out film-recipes.js   # for pratik's Film Recipes app
```

## Existing tools

Other tools work with Fujifilm recipe metadata. fujitag differs mainly in building its recipe list automatically (and exporting it), matching tweaked recipes ("Like …"), and keeping your own metadata: it only adds or replaces its own title, description lines and keywords.

| Tool | What it does | Difference from fujitag |
|---|---|---|
| [Fuji Recipe Tagger](https://github.com/adrian-gadient/fuji-recipe-tagger) (Adrian Gadient; Bash, Miller, ExifTool; MIT) | Compares the settings in JPEG/HEIC files with a recipe list you build yourself, and writes the name of an exact match as a keyword into the file | Exact matches only; you type the recipe list. Its list of tags confirmed ours |
| [fuji-exif-rename](https://github.com/Sinled/fuji-exif-rename) (Python, ExifTool, Alfred workflow) | Renames files with settings and a matched recipe name, e.g. `DSCF2289_[HDR][01][VibrantArizona].JPG` | Renames files instead of writing metadata; a small built-in recipe list |
| [victorhqc/fuji](https://github.com/victorhqc/fuji) (Rust) | Library that reads recipe settings from EXIF through ExifTool | A building block; no recipe names |
| [Rodney Dyer's script](https://www.rodneydyer.com/extracting-fujifilm-simulation-data/) (shell, ExifTool) | Copies the recipe settings into fields Apple Photos and Lightroom show | Shows settings, not recipe names |
| [fuji-recipes](https://www.npmjs.com/package/fuji-recipes) (TypeScript) | Parses recipe settings from a Fujifilm MakerNote | A building block for web apps |
| Fujifilm X RAW Studio | Shows a shot's full settings | One photo at a time; no recipe names |
| [Film Recipes](https://pratik2358.github.io/fuji-recipes/) ([pratik2358/fuji-recipes](https://github.com/pratik2358/fuji-recipes); web app) | Writes a recipe to a camera's custom setting (C1–C7) over USB, with previews; you can paste recipes and keep your own | Doesn't look at photos. `fujitag recipes -format pratik` adds your recipe list to it |

Many more tools write recipes to a camera, over USB or Bluetooth: see the [survey](docs/camera-transfer.md#tools-and-libraries).

## Credits

- Recipes: [Fuji X Weekly](https://fujixweekly.com) and the photographers credited there. fujitag reads the published articles for your own use; it doesn't redistribute them. Consider supporting the site or its app.
- Metadata: [ExifTool](https://exiftool.org) by Phil Harvey, and its [FujiFilm tag documentation](https://exiftool.org/TagNames/FujiFilm.html).
- [Fuji Recipe Tagger](https://github.com/adrian-gadient/fuji-recipe-tagger), for showing which tags identify a recipe and how ExifTool stores them.

## License

[BSD 3-Clause](LICENSE).
