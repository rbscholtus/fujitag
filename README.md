# fujitag

Recognises the Fujifilm film simulation recipe a photo was taken with, and writes it where your photo apps show it.

Fujifilm cameras record every recipe setting (film simulation, grain, Color Chrome, white balance and shift, tones, clarity …) in the photo's metadata, but not the name you gave the custom setting, nor which C1–C7 slot you used. fujitag compares those settings with the X-Trans V and X-Trans IV recipes published on [Fuji X Weekly](https://fujixweekly.com), including the versions of a recipe for different sensors, and records the result:

- **Title**: the file name and the recipe: `DSCF0001 - Kodak Gold 200 (Classic Chrome)` for an exact match; `DSCF0001 - Like Kodak Gold 200 (Classic Chrome)` when one or two settings were changed (for example white balance switched for the scene); `DSCF0001 - Velvia` when no recipe matches
- **Description**: the recipe again (Apple Photos on the iPhone doesn't show titles), for a partial ("Like …") match what differs, and the settings: `Recipe: Kodak Gold 200 (Classic Chrome)` and on the next line `Settings: DR400 · H -1.5 S +0.5 · Color +3 · …`
- **Keywords**: `Recipe: Kodak Gold 200`, `Film Sim: Classic Chrome`

By default it writes into the JPEG and HEIF (`.HIF`) files, where Apple Photos, Finder and Lightroom read it, and into the RAF's sidecar (`DSCF1234.RAF.xmp`), which FastRawViewer shows for a RAW+JPEG pair (set its *XMP files naming scheme* to `Filename.ext.xmp`). A `DSCF1234.xmp` from earlier versions is renamed to that, because Apple Photos on macOS 27.3 won't import a pair with it next to it. RAF files themselves are never modified. Your own titles, descriptions and keywords are kept. The exact match data and the full settings also go into fields of fujitag's own, which you can switch off.

**Documentation**

- [Requirements](docs/requirements.md): what it does, file types, where to record the recipe (options compared), which apps read what.
- [Matching](docs/matching.md): which settings are compared and what counts as an exact or partial match.
- [Decisions](docs/decisions.md): why it works the way it does, and the alternatives considered.
- [Usage](docs/usage.md): install, commands, flags.
- [Recipes](docs/recipes.md): how articles are parsed, the recipes.json format and vocabulary.

## Status

Pre-release.

| Phase | | Status |
|---|---|---|
| A | `fujitag scrape`: recipes.json + report from Fuji X Weekly | done |
| B | Settings decoder, matcher, dry-run CSV | done |
| C | Writing title, description, keywords and fujitag fields; RAF sidecars; cleanup | done |
| Test | 1–2 weeks of real shooting, checked in Apple Photos, FastRawViewer and Finder; docs reviewed. Done with release candidates (`v0.1.0-rc.N`) | in progress, since 2026-12-16 |
| Release | `v0.1.0` on GitHub (macOS binaries), announced to get feedback | after testing |
| D | Apple Photos library updates through `osxphotos` (only needed for photos imported before tagging) | maybe, later |

## Quick start

Install fujitag with the command at the top of the [release page](https://github.com/rbscholtus/fujitag/releases). If you download it with a browser instead, macOS blocks it until you run `xattr -d com.apple.quarantine fujitag` once; see [Usage](docs/usage.md#install).

```sh
brew install exiftool
fujitag scrape -limit 3                   # try a few articles
fujitag scrape                            # build the recipe list in ~/.fujitag
fujitag describe                          # for your AI agent: add authors and descriptions (optional)
fujitag recipes -out recipes.csv          # compare all recipes in a spreadsheet
fujitag recipes -format pratik -out film-recipes.js   # for pratik's Film Recipes app
fujitag tag -dry-run -out matches.csv ~/Pictures/2026-12-12     # what it would write; changes nothing
fujitag tag ~/Pictures/2026-12-12                                 # write it
```

## Existing tools

Other tools work with Fujifilm recipe metadata. fujitag differs mainly in building its recipe list automatically, matching tweaked recipes ("Like …"), and keeping your own metadata: it only adds or replaces its own description line and keywords.

| Tool | What it does | Difference from fujitag |
|---|---|---|
| [Fuji Recipe Tagger](https://github.com/adrian-gadient/fuji-recipe-tagger) (Adrian Gadient; Bash, Miller, ExifTool; MIT) | Compares the settings in JPEG/HEIC files with a recipe list you build yourself, and writes the name of an exact match as a keyword into the file | Exact matches only; you type the recipe list. Its list of tags confirmed ours |
| [fuji-exif-rename](https://github.com/Sinled/fuji-exif-rename) (Python, ExifTool, Alfred workflow) | Renames files with settings and a matched recipe name, e.g. `DSCF2289_[HDR][01][VibrantArizona].JPG` | Renames files instead of writing metadata; a small built-in recipe list |
| [victorhqc/fuji](https://github.com/victorhqc/fuji) (Rust) | Library that reads recipe settings from EXIF through ExifTool | A building block; no recipe names |
| [Rodney Dyer's script](https://www.rodneydyer.com/extracting-fujifilm-simulation-data/) (shell, ExifTool) | Copies the recipe settings into fields Apple Photos and Lightroom show | Shows settings, not recipe names |
| [fuji-recipes](https://www.npmjs.com/package/fuji-recipes) (TypeScript) | Parses recipe settings from a Fujifilm MakerNote | A building block for web apps |
| Fujifilm X RAW Studio | Shows a shot's full settings | One photo at a time; no recipe names |
| [Film Recipes](https://pratik2358.github.io/fuji-recipes/) ([pratik2358/fuji-recipes](https://github.com/pratik2358/fuji-recipes); web app) | Writes a recipe to a camera's custom setting (C1–C7) over USB, with previews; you can paste recipes and keep your own | Doesn't look at photos. `fujitag recipes -format pratik` adds your recipe list to it |

## Credits

- Recipes: [Fuji X Weekly](https://fujixweekly.com) and the photographers credited there. fujitag reads the published articles for your own use; it doesn't redistribute them. Consider supporting the site or its app.
- Metadata: [ExifTool](https://exiftool.org) by Phil Harvey, and its [FujiFilm tag documentation](https://exiftool.org/TagNames/FujiFilm.html).
- [Fuji Recipe Tagger](https://github.com/adrian-gadient/fuji-recipe-tagger), for showing which tags identify a recipe and how ExifTool stores them.

## License

[BSD 3-Clause](LICENSE).
