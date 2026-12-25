# Requirements

What fujitag must do, and why it writes metadata where it does. The matching rules are in [matching.md](matching.md); how to run it is in [usage.md](usage.md); the reasoning behind the main choices, with the alternatives considered, is in [decisions.md](decisions.md).

## Contents

- [Contents](#contents)
- [Goal](#goal)
- [Principles](#principles)
- [File types](#file-types)
- [Where to record it: the options compared](#where-to-record-it-the-options-compared)
- [Decisions](#decisions)
- [Fields](#fields)
- [Behaviour](#behaviour)
- [Which apps read what](#which-apps-read-what)
- [Phases](#phases)

## Goal

For every Fujifilm photo in a folder tree (JPEG, HEIF and RAF), work out which film simulation recipe it was taken with and record that where photo apps show it. By default:

- **Title**: the file name and the recipe: `DSCF0001 - Kodak Gold 200 (Classic Chrome)` for an exact match, `DSCF0001 - Like Kodak Gold 200 (Classic Chrome)` for a partial match, `DSCF0001 - Velvia` when no recipe matches. Apple Photos shows the title under the thumbnails, instead of the file name.
- **Description**: the recipe (`Recipe: Kodak Gold 200 (Classic Chrome)`, or `Film Sim: Velvia` without one), for a partial match what differs (`Differs: DR800 (recipe DR400)`), and the settings, abbreviated (`Settings: DR400 · H -1.5 S +0.5 · Color +3 · …`), each on its own line.
- **Keywords**: `Recipe: Kodak Gold 200` and `Film Sim: Classic Chrome`, for searching and smart albums.

The camera records every recipe setting in the Fujifilm MakerNote, but not the name you gave the custom setting, nor which C1–C7 slot was used. Recognising the recipe from its settings is the only way.

## Principles

1. **The label means the camera's settings when the shot was taken.** A RAF records the same settings as its JPEG, and its embedded preview shows that look, so the recipe applies to the RAF too. Camera-converted JPEGs (RAW conversion in the camera) carry their own settings and get their own label. But fujitag **never writes into a RAF file**: original raw files are left byte-for-byte untouched. A RAF gets the recipe in its sidecar, `DSCF1234.RAF.xmp`, which FastRawViewer reads, and that sidecar is only created when the RAF exists.
2. **Show it where the apps show it.** Apple Photos shows only the title under its thumbnails, and FastRawViewer shows title and description. So the recipe is the title, and the description holds the settings. Each field can be switched off with `-field`.
3. **Never lose metadata you wrote yourself.** fujitag only adds or replaces its own, recognisable parts.

## File types

| Type | Extensions | Read settings | Gets a recipe |
|---|---|---|---|
| JPEG | `.JPG`, `.JPEG` | yes | yes |
| HEIF | `.HIF` (what Fujifilm cameras write), `.HEIC`, `.HEIF` | yes | yes (XMP only; HEIF has no IPTC) |
| Fujifilm RAW | `.RAF` | yes; a RAW+JPEG pair is matched once, on the JPEG | in its sidecar `DSCF1234.RAF.xmp` only; the RAF file is never written |

- R1. Read the recipe settings with ExifTool (`exiftool -j -n`), in one pass over the folder tree.
- R2. Never write to (or delete or rename) a RAF file. Its sidecar `DSCF1234.RAF.xmp` may hold the recipe, but is only created when the RAF exists (`DSCF1234.JPG.xmp`: when the JPEG exists).
- R3. Skip macOS `._*` files and hidden folders, which external drives collect.

## Where to record it: the options compared

Where (in the file or in a sidecar) and which field (Title, Description, Keywords, or fields of our own) are separate choices.

| | Ease of writing | Disk clutter | Apps that show it | Risk to hand-written metadata | Notes |
|---|---|---|---|---|---|
| **Sidecar (.xmp)** | Easy and safe: a separate small file; the photo is never touched | One extra file per photo | FastRawViewer (with the `Filename.ext.xmp` naming scheme), digiKam, darktable. Ignored by Apple Photos and Finder | Low, but lost when the photo is renamed or moved without it | Named after the file: `DSCF1234.RAF.xmp`, which FastRawViewer uses for a RAW+JPEG pair. A shared `DSCF1234.xmp` makes Apple Photos (macOS 27.3) refuse the pair, so it isn't used: one from earlier versions is renamed to `DSCF1234.RAF.xmp` (D3) |
| **In the file (embedded)** | Easy with ExifTool; rewrites the JPEG/HEIF, keeping its modified date with `-P` (confirmed in Finder) | None | Apple Photos (at import), Finder, Lightroom, FastRawViewer, digiKam | Depends on the field (below) | Travels with the photo everywhere: copies, exports, uploads |
| **Title field** | Easy | None | Widest; Photos shows it most prominently | **Highest**: the field people fill in themselves | Used for the recipe (default), but only written when empty or holding fujitag's own value |
| **Description / Caption field** | Easy; our line must be merged with any existing text | None | Photos (Caption), Finder, Lightroom (Caption), FastRawViewer (XMP panel, 1–3 lines), digiKam | **High** if overwritten; **low** when fujitag only replaces its own line | Used for the settings (default) |
| **Keywords / Tags** | Easy; must be merged with existing keywords | None | Photos (Smart Albums), Lightroom, Finder, digiKam. FastRawViewer doesn't show them | **Low** with prefixed keywords (`Recipe: …`), so re-runs remove only ours | Used (default): for searching and filtering |
| **Finder Tags (coloured)** | macOS file attribute, not photo metadata | `._` files on exFAT drives | Finder only; lost on import into Photos | Low | Not used |
| **Our own fields** (`fujitag:` XMP namespace) | Needs an ExifTool config defining the namespace; fujitag ships it | None | None: only ExifTool and fujitag read them | **None**: no one else writes there | Used as the exact, machine-readable record; can be skipped |

## Decisions

- R4. **Default `-write both`**: into the JPEG/HEIF itself (what Apple Photos, Finder and Lightroom read), and, when there is a RAF, into its sidecar `DSCF1234.RAF.xmp` (what FastRawViewer reads for a RAW+JPEG pair). A RAF without a JPEG is matched on its own settings and gets only the sidecar.
- R5. `-write jpeg`: only into the JPEG/HEIF. `-write sidecar`: only into sidecars: `DSCF1234.RAF.xmp` for a RAW+JPEG pair and a RAF alone, `DSCF1234.JPG.xmp` for a JPEG/HEIF alone; the photos themselves aren't touched. FastRawViewer's *XMP files naming scheme* must be `Filename.ext.xmp`. In no mode is a RAF file written. A sidecar is created only when the file it's named after exists, and in `-write both` only for a RAF.
- R6. Writing into a file keeps its modification date (`exiftool -P`) and leaves no `_original` copies unless `-backup` is given.
- R7. **Which fields**: `-field` takes one or more of `title`, `description` and `keywords`, comma-separated; the default is all three. This is separate from `-write`, which says *where*; every field can go in every place.
- R7a. **One place at a time.** fujitag removes its own recipe information from the places it isn't writing to, so a photo never carries two versions that can disagree:
  - From the fields not chosen: switching from `-field title` to `-field description` removes fujitag's title.
  - It always removes fujitag's parts from sidecars it doesn't write to: a pair's `DSCF1234.JPG.xmp`, and with `-write jpeg` also `DSCF1234.RAF.xmp`; with `-write sidecar` from inside the JPEG/HEIF.
  - The shared `DSCF1234.xmp` of earlier versions is renamed to `DSCF1234.RAF.xmp` (for a JPEG/HEIF without a RAF, `DSCF1234.JPG.xmp`) while it's written, keeping everything of the user's, or deleted if nothing else is left. If the new name already exists, the old file is only cleaned and a warning says to merge them by hand, because Apple Photos won't import the pair while it's there. With `-no-cleanup`, a `DSCF1234.xmp` that isn't written to is left alone.
  - It also replaces or removes what the old `fuji-filmsim-to-xmp.command` script wrote: a Title in `DSCF1234.xmp` that is exactly a film simulation name, or a recipe title in the `Kodak Gold 200 · Classic Chrome` form. Nothing else.
  - Only fujitag's own parts are removed. Other text, keywords, ratings and labels stay. A sidecar with nothing else left in it (only ExifTool's toolkit note, dates and FastRawViewer's `SidecarForExtension`) is deleted; photos and RAF files are never deleted or renamed.
  - `-no-cleanup` turns this off.

## Fields

- R8. **Description** (`XMP-dc:Description`, JPEG also `IPTC:Caption-Abstract`): these lines:

  ```
  Recipe: Like Kodak Gold 200 (Classic Chrome)      "Recipe: Kodak Gold 200 (…)" if exact; "Film Sim: Velvia" without a recipe
  Differs: DR800 (recipe DR400)                     only for a partial match
  Settings: DR800 · H -1.5 S +0.5 · Color +3 · …    without the film simulation, which is in the first line
  ```

  fujitag owns the lines starting with `Recipe:`, `Film Sim:`, `Differs:` and `Settings:` (and removes `Film Simulation:` lines from earlier versions). On a re-run it replaces them where they were and keeps any other text; new lines go at the end. If there is no XMP description, the IPTC caption is the starting text. Whether settings are written abbreviated or in full is a constant in the code (`internal/tag/output.go`): abbreviated for the description, full for `fujitag:Settings`.
- R8a. **Title** (`XMP-dc:Title`, JPEG also `IPTC:ObjectName`): the file name without extension, ` - `, and `Kodak Gold 200 (Classic Chrome)`, `Like Kodak Gold 200 (Classic Chrome)` or `Velvia`. The file name is kept because Apple Photos shows it when there is no title. A RAW+JPEG pair shares the name, so the JPEG and the RAF's sidecar get the same title. Written only when the title is empty or still holds the value fujitag wrote last time (known from the `fujitag:` fields, or by its form when those are switched off; titles without the file name, from earlier versions, are recognised too). `-force` overwrites any title.
- R9. **Keywords**: `Recipe: Kodak Gold 200` (for exact and partial matches; one per name when recipes are identical) and `Film Sim: Classic Chrome` in `XMP-dc:Subject` (JPEG also `IPTC:Keywords`), and `Recipe|Kodak Gold 200`, `Film Sim|Classic Chrome` in `XMP-lr:HierarchicalSubject`. The prefixes let a re-run replace them without touching your own keywords; the older `Film Simulation:` prefix is recognised too.
- R10. **fujitag fields**, on by default, skipped with `-no-fujitag-fields`. In the `fujitag` XMP namespace:

  | Field | Example |
  |---|---|
  | `FilmSimulation` | `Classic Chrome` |
  | `Recipe` | `Kodak Gold 200` (empty when there's no match) |
  | `Variant` | the sensors of the matched variant, e.g. `X-Trans IV`, or `X-Trans IV, adapted for X-Trans V` |
  | `Match` | `exact`, `partial` or `none` |
  | `Score` | `2` |
  | `Differences` | `Clarity 0 (recipe −2)` |
  | `RecipeURL` | the article it came from |
  | `Settings` | the photo's full settings, `Film Simulation: Classic Chrome; Dynamic Range: DR400; Highlight: -1.5; …`, in the same form as Fuji X Weekly articles |
  | `Version` | the fujitag version that last changed the file; a newer version alone is no reason to rewrite it |

  The namespace is `https://github.com/rbscholtus/fujitag/ns/1.0/`, defined in an ExifTool config built into fujitag (`internal/tag/fujitag.config`; use it with `exiftool -config` to read the fields yourself). `Settings` records the photo's settings themselves, so they can be read without decoding the MakerNote again, and a later fujitag (or another tool) can re-match without the original camera data.
- R11. `XMP-xmp:MetadataDate` is set to the time of writing, so FastRawViewer prefers it over an older sidecar.

## Behaviour

- R12. `-dry-run` changes nothing and writes a CSV: file, film simulation, best recipe, score, the description that would be written, notes, the settings, and which fields of which files would change. The same CSV can be written during a real run with `-out`.
- R13. Re-running is safe and quick: files whose fields already have the right values are skipped.
- R14. ExifTool runs once to read and once to write (an argument file), not once per photo. It reports the result per file: one file that can't be written doesn't stop the others.
- R17. Files locked in macOS are skipped with a message, never unlocked.
- R15. Works offline after the one-time scrape; only `fujitag scrape` uses the network.
- R16. The recipe list is personal: scraped pages and `recipes.json` stay on the user's machine, in `~/.fujitag`, and are never committed or published.

## Which apps read what

Based on the apps' documentation and user reports, and checked on a Mac with X-T5 files where it says *checked*.

| App | Embedded in JPEG | Embedded in HEIF | Sidecar `DSCF1234.RAF.xmp` | Shows |
|---|---|---|---|---|
| **FastRawViewer** | yes; uses the newer of embedded and sidecar (by `xmp:MetadataDate`) | only with *Preferences → XMP → Use XMP for HEIC/HEIF files* | yes, with *Preferences → XMP → XMP files naming scheme* set to `Filename.ext.xmp` | Title and Description (XMP panel, Filmstrip tooltip). *Checked*: a RAW+JPEG pair shown as one item uses the RAF and its sidecar `DSCF1234.RAF.xmp`, and saves ratings and labels there, which is why `-write both` (the default) also writes that sidecar |
| **Apple Photos** | yes, **at import only** | yes, at import | no (*checked*: a RAF imported with its sidecar has no title). Since **macOS 27.3**, a `DSCF1234.xmp` next to a RAW+JPEG pair makes the whole import fail; `DSCF1234.RAF.xmp` doesn't (*checked*, D3) | *Checked*: the Title under the thumbnails (*View → Metadata → Titles*), which is why the recipe is the title; Caption and Keywords in the Info window. On the **iPhone** the title isn't shown (seen during testing), which is why the description starts with the recipe |
| **Finder Get Info / Spotlight** | yes | yes | no | *Checked*: Description and Keywords in Get Info. Gallery view shows neither and can't be set to (it shows only Finder Tags, which fujitag doesn't use). Writing keeps the file's Modified date |
| **Lightroom Classic** | yes | yes (older versions used sidecars) | no: it reads only `DSCF1234.xmp`, for raw files | Caption, Keywords |
| **digiKam** | yes | yes (with its ExifTool backend) | yes (`.ext.xmp` naming, the default) | Caption, Tags |

Apple Photos reads the file once, when you import it, and doesn't read it again. So run fujitag **before** importing, or (phase D) update photos already in the library through `osxphotos`.

## Phases

| Phase | Delivers | Status |
|---|---|---|
| A | `fujitag scrape`: recipes.json + report from Fuji X Weekly | done |
| B | Settings decoder, matcher, `-dry-run` CSV; checked on reference shots | done |
| C | Writing title, description and keywords and the fujitag fields, in the JPEG/HEIF and the RAF's sidecar, and cleaning up the other places (R4–R11); replaces the old `fuji-filmsim-to-xmp.command` script | done; checked in Apple Photos, FastRawViewer and Finder |
| Recipes | `fujitag recipes`: export as CSV, text and for Film Recipes; `fujitag describe`: authors and descriptions from your AI agent | done |
| Test | 1–2 weeks of real shooting: every result checked in the apps, matching rules tuned, docs reviewed for new users. Done with release candidates (`v0.1.0-rc.N`) | in progress, since 2026-12-16 |
| Release | `v0.1.0`: first full GitHub release, with macOS binaries; announced (r/fujifilm, Fuji X Weekly community, film simulation groups) to get feedback | after testing |
| D | Apple Photos: update photos already in the library through `osxphotos`. Only needed for photos imported before they were tagged | maybe, later |
