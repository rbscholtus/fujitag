# Requirements

What fujitag must do, and why it writes metadata where it does. The matching rules are in [matching.md](matching.md); how to run it is in [usage.md](usage.md); the reasoning behind the main choices, with the alternatives considered, is in [decisions.md](decisions.md).

## Goal

For every Fujifilm photo in a folder tree (JPEG, HEIF and RAF), work out which film simulation recipe it was taken with and record that where photo apps show it. By default:

- **Title**: the file name and the recipe: `DSCF0001 - Kodak Gold 200 (Classic Chrome)` for an exact match, `DSCF0001 - Like Kodak Gold 200 (Classic Chrome)` for a partial match, `DSCF0001 - Velvia` when no recipe matches. Apple Photos shows the title under the thumbnails, instead of the file name.
- **Description**: the recipe (`Recipe: Kodak Gold 200 (Classic Chrome)`, or `Film Sim: Velvia` without one), for a partial match what differs (`Differs: DR800 (recipe DR400)`), and the settings, abbreviated (`Settings: DR400 · H -1.5 S +0.5 · Color +3 · …`), each on its own line.
- **Keywords**: `Recipe: Kodak Gold 200` and `Film Sim: Classic Chrome`, for searching and smart albums.

The camera records every recipe setting in the Fujifilm MakerNote, but not the name you gave the custom setting, nor which C1–C7 slot was used. Recognising the recipe from its settings is the only way.

## Principles

1. **The label means the camera's settings when the shot was taken.** A RAF records the same settings as its JPEG, and its embedded preview shows that look, so the recipe applies to the RAF too. Camera-converted JPEGs (RAW conversion in the camera) carry their own settings and get their own label. But fujitag **never writes into a RAF file**: original raw files are left byte-for-byte untouched. A RAF gets the recipe in its sidecar, `DSCF1234.xmp`, which FastRawViewer and Lightroom read, and that sidecar is only created when the RAF exists.
2. **Show it where the apps show it.** Apple Photos shows only the title under its thumbnails, and FastRawViewer shows title and description. So the recipe is the title, and the description holds the settings. Each field can be switched off with `-field`.
3. **Never lose metadata you wrote yourself.** fujitag only adds or replaces its own, recognisable parts.

## File types

| Type | Extensions | Read settings | Gets a recipe |
|---|---|---|---|
| JPEG | `.JPG`, `.JPEG` | yes | yes |
| HEIF | `.HIF` (what Fujifilm cameras write), `.HEIC`, `.HEIF` | yes | yes (XMP only; HEIF has no IPTC) |
| Fujifilm RAW | `.RAF` | yes; a RAW+JPEG pair is matched once, on the JPEG | in its shared sidecar `DSCF1234.xmp` only; the RAF file is never written |

- R1. Read the recipe settings with ExifTool (`exiftool -j -n`), in one pass over the folder tree.
- R2. Never write to (or delete) a RAF file. The shared sidecar `DSCF1234.xmp` may hold the recipe, but is only created when the RAF, JPEG or HEIF it belongs to exists.
- R3. Skip macOS `._*` files and hidden folders, which external drives collect.

## Where to record it: the options compared

Where (in the file or in a sidecar) and which field (Title, Description, Keywords, or fields of our own) are separate choices.

| | Ease of writing | Disk clutter | Apps that show it | Risk to hand-written metadata | Notes |
|---|---|---|---|---|---|
| **Sidecar (.xmp)** | Easy and safe: a separate small file; the photo is never touched | One extra file per photo | FastRawViewer, Lightroom (raw files only), digiKam. Ignored by Apple Photos and Finder | Low, but lost when the photo is renamed or moved without it | `DSCF1234.xmp` is shared by `DSCF1234.RAF` and `.JPG` in FastRawViewer and Lightroom, which is what makes a RAW+JPEG pair show the recipe there. One shared sidecar per shot: the label applies to the JPEG and the RAF alike. `DSCF1234.JPG.xmp` isn't used (only cleaned up from earlier versions) |
| **In the file (embedded)** | Easy with ExifTool; rewrites the JPEG/HEIF, keeping its modified date with `-P` (confirmed in Finder) | None | Apple Photos (at import), Finder, Lightroom, FastRawViewer, digiKam | Depends on the field (below) | Travels with the photo everywhere: copies, exports, uploads |
| **Title field** | Easy | None | Widest; Photos shows it most prominently | **Highest**: the field people fill in themselves | Used for the recipe (default), but only written when empty or holding fujitag's own value |
| **Description / Caption field** | Easy; our line must be merged with any existing text | None | Photos (Caption), Finder, Lightroom (Caption), FastRawViewer (XMP panel, 1–3 lines), digiKam | **High** if overwritten; **low** when fujitag only replaces its own line | Used for the settings (default) |
| **Keywords / Tags** | Easy; must be merged with existing keywords | None | Photos (Smart Albums), Lightroom, Finder, digiKam. FastRawViewer doesn't show them | **Low** with prefixed keywords (`Recipe: …`), so re-runs remove only ours | Used (default): for searching and filtering |
| **Finder Tags (coloured)** | macOS file attribute, not photo metadata | `._` files on exFAT drives | Finder only; lost on import into Photos | Low | Not used |
| **Our own fields** (`fujitag:` XMP namespace) | Needs an ExifTool config defining the namespace; fujitag ships it | None | None: only ExifTool and fujitag read them | **None**: no one else writes there | Used as the exact, machine-readable record; can be skipped |

## Decisions

- R4. **Default `-write both`**: into the JPEG/HEIF itself (what Apple Photos, Finder and Lightroom read), and, when there is a RAF, into its sidecar `DSCF1234.xmp` (what FastRawViewer reads for a RAW+JPEG pair, and Lightroom for the RAF). A RAF without a JPEG is matched on its own settings and gets only the sidecar.
- R5. `-write jpeg`: only into the JPEG/HEIF. `-write sidecar`: only into the shared sidecar `DSCF1234.xmp`, for a RAW+JPEG pair, a JPEG alone and a RAF alone; the photos themselves aren't touched (FastRawViewer's *XMP files naming scheme* must be the `DSCF1234.xmp` one). In no mode is a RAF file written. `DSCF1234.xmp` is created only for a shot whose files exist, and in `-write both` only when there is a RAF.
- R6. Writing into a file keeps its modification date (`exiftool -P`) and leaves no `_original` copies unless `-backup` is given.
- R7. **Which fields**: `-field` takes one or more of `title`, `description` and `keywords`, comma-separated; the default is all three. This is separate from `-write`, which says *where*; every field can go in every place.
- R7a. **One place at a time.** fujitag removes its own recipe information from the places it isn't writing to, so a photo never carries two versions that can disagree:
  - From the fields not chosen: switching from `-field title` to `-field description` removes fujitag's title.
  - It always removes fujitag's parts from `DSCF1234.JPG.xmp` (no longer used); with `-write jpeg` also from `DSCF1234.xmp`; with `-write sidecar` from inside the JPEG/HEIF.
  - It also replaces or removes what the old `fuji-filmsim-to-xmp.command` script wrote: a Title in `DSCF1234.xmp` that is exactly a film simulation name, or a recipe title in the `Kodak Gold 200 · Classic Chrome` form. Nothing else.
  - Only fujitag's own parts are removed. Other text, keywords, ratings and labels stay. A sidecar with nothing else left in it (only ExifTool's toolkit note and dates) is deleted; photos and RAF files are never deleted.
  - `-no-cleanup` turns this off.

## Fields

- R8. **Description** (`XMP-dc:Description`, JPEG also `IPTC:Caption-Abstract`): these lines:

  ```
  Recipe: Like Kodak Gold 200 (Classic Chrome)      "Recipe: Kodak Gold 200 (…)" if exact; "Film Sim: Velvia" without a recipe
  Differs: DR800 (recipe DR400)                     only for a partial match
  Settings: DR800 · H -1.5 S +0.5 · Color +3 · …    without the film simulation, which is in the first line
  ```

  fujitag owns the lines starting with `Recipe:`, `Film Sim:`, `Differs:` and `Settings:` (and removes `Film Simulation:` lines from earlier versions). On a re-run it replaces them where they were and keeps any other text; new lines go at the end. If there is no XMP description, the IPTC caption is the starting text. Whether settings are written abbreviated or in full is a constant in the code (`internal/tag/output.go`): abbreviated for the description, full for `fujitag:Settings`.
- R8a. **Title** (`XMP-dc:Title`, JPEG also `IPTC:ObjectName`): the file name without extension, ` - `, and `Kodak Gold 200 (Classic Chrome)`, `Like Kodak Gold 200 (Classic Chrome)` or `Velvia`. The file name is kept because Apple Photos shows it when there is no title. A RAW+JPEG pair shares the name, so the JPEG and the shared sidecar get the same title. Written only when the title is empty or still holds the value fujitag wrote last time (known from the `fujitag:` fields, or by its form when those are switched off; titles without the file name, from earlier versions, are recognised too). `-force` overwrites any title.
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
- R14. ExifTool runs once to read and once to write (an argument file), not once per photo.
- R15. Works offline after the one-time scrape; only `fujitag scrape` uses the network.
- R16. The recipe list is personal: scraped pages and `recipes.json` stay on the user's machine, in `~/.fujitag`, and are never committed or published.

## Which apps read what

Based on the apps' documentation and user reports, and checked on a Mac with X-T5 files where it says *checked*.

| App | Embedded in JPEG | Embedded in HEIF | Sidecar `DSCF1234.xmp` | Shows |
|---|---|---|---|---|
| **FastRawViewer** | yes; uses the newer of embedded and sidecar (by `xmp:MetadataDate`) | only with *Preferences → XMP → Use XMP for HEIC/HEIF files* | yes, with the `DSCF1234.xmp` naming scheme | Title and Description (XMP panel, Filmstrip tooltip). *Checked*: a RAW+JPEG pair shown as one item uses the RAF and its sidecar `DSCF1234.xmp`, which is why `-write both` (the default) also writes that sidecar |
| **Apple Photos** | yes, **at import only** | yes, at import | no | *Checked*: the Title under the thumbnails (*View → Metadata → Titles*), which is why the recipe is the title; Caption and Keywords in the Info window. On the **iPhone** the title isn't shown (seen during testing), which is why the description starts with the recipe |
| **Finder Get Info / Spotlight** | yes | yes | no | *Checked*: Description and Keywords in Get Info. Gallery view shows neither and can't be set to (it shows only Finder Tags, which fujitag doesn't use). Writing keeps the file's Modified date |
| **Lightroom Classic** | yes | yes (older versions used sidecars) | no (sidecars for raw files only) | Caption, Keywords |
| **digiKam** | yes | yes (with its ExifTool backend) | yes (`.JPG.xmp` naming) | Caption, Tags |

Apple Photos reads the file once, when you import it, and doesn't read it again. So run fujitag **before** importing, or (phase D) update photos already in the library through `osxphotos`.

## Phases

| Phase | Delivers | Status |
|---|---|---|
| A | `fujitag scrape`: recipes.json + report from Fuji X Weekly | done |
| B | Settings decoder, matcher, `-dry-run` CSV; checked on reference shots | done |
| C | Writing title, description and keywords and the fujitag fields, in the JPEG/HEIF and the shared sidecar, and cleaning up the other places (R4–R11); replaces the old `fuji-filmsim-to-xmp.command` script | done; checked in Apple Photos, FastRawViewer and Finder |
| Test | 1–2 weeks of real shooting: every result checked in the apps, matching rules tuned, docs reviewed for new users. Done with a release candidate, `v0.1.0-rc.1` | in progress, since 2026-12-16 |
| Release | `v0.1.0`: first full GitHub release, with macOS binaries; announced (r/fujifilm, Fuji X Weekly community, film simulation groups) to get feedback | after testing |
| D | Apple Photos: update photos already in the library through `osxphotos`. Only needed for photos imported before they were tagged | maybe, later |
