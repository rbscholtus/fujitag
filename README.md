# fujitag

Recognises the Fujifilm film simulation recipe a photo was taken with, and writes it where your photo apps show it.

Fujifilm cameras record every recipe setting (film simulation, grain, Color Chrome, white balance and shift, tones, clarity …) in the photo's metadata, but not the name you gave the custom setting, nor which C1–C7 slot you used. fujitag compares those settings with the X-Trans V and X-Trans IV recipes published on [Fuji X Weekly](https://fujixweekly.com), including the versions of a recipe for different sensors, and adds a line to the photo's description:

- `Recipe: Kodak Gold 200 (Classic Chrome)`: an exact match
- `Recipe: ≈ Kodak Gold 200 (Classic Chrome)`: close, with one or two settings changed (for example white balance switched for the scene), plus what differs
- `Film Sim: Velvia`: no recipe matches, so just the film simulation

It writes into JPEG and HEIF (`.HIF`) files by default, where Apple Photos, Finder, Lightroom and FastRawViewer show it, or into sidecars if you prefer. The description is the default field; the title or keywords are options. Your own descriptions, titles and keywords are kept. RAF files never get a recipe: the camera applies the film simulation only to the JPEG/HEIF, so fujitag doesn't write to RAF files or to sidecars that apply to them. The exact match data and the full settings also go into fields of fujitag's own, which you can switch off.

**Documentation**

- [Requirements](docs/requirements.md): what it does, file types, where to record the recipe (options compared), which apps read what.
- [Matching](docs/matching.md): which settings are compared and what counts as an exact or partial match.
- [Usage](docs/usage.md): install, commands, flags.
- [Recipes](docs/recipes.md): how articles are parsed, the recipes.json format and vocabulary.

## Status

Pre-release.

| Phase | | Status |
|---|---|---|
| A | `fujitag scrape`: recipes.json + report from Fuji X Weekly | done |
| B | Settings decoder, matcher, dry-run CSV | done |
| C | Writing the description, keywords and fujitag fields | in progress: built, to be checked in the apps |
| D | Apple Photos library updates through `osxphotos` | later |

## Quick start

```sh
brew install exiftool
xattr -d com.apple.quarantine fujitag     # once, after downloading a release
fujitag scrape --limit 3                  # try a few articles
fujitag scrape                            # build recipes.json + scrape-report.md
fujitag tag -dry-run -out matches.csv ~/Pictures/2026-12-12     # what it would write; changes nothing
fujitag tag ~/Pictures/2026-12-12                                 # write it
```

## Existing tools

Other tools work with Fujifilm recipe metadata. fujitag differs mainly in building its recipe list automatically, matching tweaked recipes (≈), and keeping your own metadata: it only adds or replaces its own description line and keywords.

| Tool | What it does | Difference from fujitag |
|---|---|---|
| [Fuji Recipe Tagger](https://github.com/adrian-gadient/fuji-recipe-tagger) (Adrian Gadient; Bash, Miller, ExifTool; MIT) | Compares the settings in JPEG/HEIC files with a recipe list you build yourself, and writes the name of an exact match as a keyword into the file | Exact matches only; you type the recipe list. Its list of tags confirmed ours |
| [fuji-exif-rename](https://github.com/Sinled/fuji-exif-rename) (Python, ExifTool, Alfred workflow) | Renames files with settings and a matched recipe name, e.g. `DSCF2289_[HDR][01][VibrantArizona].JPG` | Renames files instead of writing metadata; a small built-in recipe list |
| [victorhqc/fuji](https://github.com/victorhqc/fuji) (Rust) | Library that reads recipe settings from EXIF through ExifTool | A building block; no recipe names |
| [Rodney Dyer's script](https://www.rodneydyer.com/extracting-fujifilm-simulation-data/) (shell, ExifTool) | Copies the recipe settings into fields Apple Photos and Lightroom show | Shows settings, not recipe names |
| [fuji-recipes](https://www.npmjs.com/package/fuji-recipes) (TypeScript) | Parses recipe settings from a Fujifilm MakerNote | A building block for web apps |
| Fujifilm X RAW Studio | Shows a shot's full settings | One photo at a time; no recipe names |

## Credits

- Recipes: [Fuji X Weekly](https://fujixweekly.com) and the photographers credited there. fujitag reads the published articles for your own use; it doesn't redistribute them. Consider supporting the site or its app.
- Metadata: [ExifTool](https://exiftool.org) by Phil Harvey, and its [FujiFilm tag documentation](https://exiftool.org/TagNames/FujiFilm.html).
- [Fuji Recipe Tagger](https://github.com/adrian-gadient/fuji-recipe-tagger), for showing which tags identify a recipe and how ExifTool stores them.

## License

[BSD 3-Clause](LICENSE).
