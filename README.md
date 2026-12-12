# fujitag

Recognises the Fujifilm film simulation recipe a photo was taken with, and writes it where your photo apps show it.

Fujifilm cameras record every recipe setting (film simulation, grain, Color Chrome, white balance and shift, tones, clarity …) in the photo's metadata, but not the name you gave the custom setting, nor which C1–C7 slot you used. fujitag compares those settings with the recipes published on [Fuji X Weekly](https://fujixweekly.com) and gives each photo a title such as:

- `Kodak Gold 200 · Classic Chrome`: an exact match
- `≈ Kodak Gold 200 · Classic Chrome`: close, with one or two settings changed (for example white balance switched for the scene)
- `Velvia`: no recipe matches, so just the film simulation

plus a description with the settings and anything that differs. It handles RAF, JPEG and HEIF (`.HIF`), and writes to XMP sidecars, into JPEG/HEIF files, or both, so the result shows up in FastRawViewer, Apple Photos, Lightroom and Finder. RAF files are never modified.

**Documentation**

- [Requirements](docs/requirements.md): what it does, file types, sidecar vs embedded, which apps read what.
- [Matching](docs/matching.md): which settings are compared and what counts as an exact or partial match.
- [Usage](docs/usage.md): install, commands, flags.
- [Recipes](docs/recipes.md): how articles are parsed, the recipes.json format and vocabulary.

## Status

Pre-release.

| Phase | | Status |
|---|---|---|
| A | `fujitag scrape`: recipes.json + report from Fuji X Weekly | done; to be checked against the real site |
| B | Settings decoder, matcher, dry-run CSV | next |
| C | Writing sidecars and embedded metadata | |
| D | Apple Photos library updates through `osxphotos` | later |

## Quick start

```sh
brew install exiftool
xattr -d com.apple.quarantine fujitag     # once, after downloading a release
fujitag scrape --limit 3                  # try a few articles
fujitag scrape                            # build recipes.json + scrape-report.md
```

## Existing tools

Other tools work with Fujifilm recipe metadata. fujitag differs mainly in building its recipe list automatically, matching tweaked recipes (≈), reading RAF files, and writing sidecars so originals stay untouched.

| Tool | What it does | Difference from fujitag |
|---|---|---|
| [Fuji Recipe Tagger](https://github.com/adrian-gadient/fuji-recipe-tagger) (Adrian Gadient; Bash, Miller, ExifTool; MIT) | Compares the settings in JPEG/HEIC files with a recipe list you build yourself, and writes the name of an exact match as a keyword into the file | Exact matches only; you type the recipe list; no RAF; no sidecars. Its list of tags confirmed ours |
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
