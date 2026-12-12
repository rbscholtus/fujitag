# Requirements

What fujitag must do, and why it writes metadata where it does. The matching rules are in [matching.md](matching.md); how to run it is in [usage.md](usage.md).

## Goal

For every Fujifilm JPEG and HEIF photo in a folder tree, work out which film simulation recipe it was taken with and record that in the photo's **description**, where photo apps show it:

- `Recipe: Kodak Gold 200 (Classic Chrome)` for an exact match
- `Recipe: ≈ Kodak Gold 200 (Classic Chrome)` for a partial match, with what differs: `differs: Clarity 0 (recipe −2)`
- `Film Sim: Velvia` when no recipe matches

The camera records every recipe setting in the Fujifilm MakerNote, but not the name you gave the custom setting, nor which C1–C7 slot was used. Recognising the recipe from its settings is the only way.

## Principles

1. **Only processed images get a recipe.** The film simulation and recipe are applied by the camera when it makes the JPEG or HEIF. A RAF file contains the unprocessed sensor data: it has the recipe's *settings* in its metadata, but the look is not applied. So fujitag never writes a recipe into a RAF file, nor into a sidecar that applies to the RAF.
2. **The recipe is a description, not a title.** "Kodak Gold 200 (Classic Chrome)" describes how the picture was rendered; it isn't what the picture is called. So the default field is Description; Title and Keywords are options (`-field`).
3. **Never lose metadata you wrote yourself.** fujitag only adds or replaces its own, recognisable parts.

## File types

| Type | Extensions | Read settings | Gets a recipe |
|---|---|---|---|
| JPEG | `.JPG`, `.JPEG` | yes | yes |
| HEIF | `.HIF` (what Fujifilm cameras write), `.HEIC`, `.HEIF` | yes | yes (XMP only; HEIF has no IPTC) |
| Fujifilm RAW | `.RAF` | yes, for `-dry-run` reports | **no**: never written to, and no sidecar |

- R1. Read the recipe settings with ExifTool (`exiftool -j -n`), in one pass over the folder tree.
- R2. Never write to a RAF file, and never create or change a sidecar that applies to one.
- R3. Skip macOS `._*` files and hidden folders, which external drives collect.

## Where to record it: the options compared

Where (in the file or in a sidecar) and which field (Title, Description, Keywords, or fields of our own) are separate choices.

| | Ease of writing | Disk clutter | Apps that show it | Risk to hand-written metadata | Notes |
|---|---|---|---|---|---|
| **Sidecar (.xmp)** | Easy and safe: a separate small file; the photo is never touched | One extra file per photo | FastRawViewer, Lightroom (raw files only), digiKam. Ignored by Apple Photos and Finder | Low, but lost when the photo is renamed or moved without it | `DSCF1234.xmp` is shared by `DSCF1234.RAF` and `.JPG` in FastRawViewer and Lightroom, so a recipe written there would appear on the RAF too (see principle 1). Only `DSCF1234.JPG.xmp` naming is safe |
| **In the file (embedded)** | Easy with ExifTool; rewrites the JPEG/HEIF, keeping its modified date with `-P` (confirmed in Finder) | None | Apple Photos (at import), Finder, Lightroom, FastRawViewer, digiKam | Depends on the field (below) | Travels with the photo everywhere: copies, exports, uploads |
| **Title field** | Easy | None | Widest; Photos shows it most prominently | **Highest**: the field people fill in themselves | Option only (`-field title`), and only written when empty or holding fujitag's own value |
| **Description / Caption field** | Easy; our line must be merged with any existing text | None | Photos (Caption), Finder, Lightroom (Caption), FastRawViewer (XMP panel, 1–3 lines), digiKam | **High** if overwritten; **low** when fujitag only replaces its own line | Used: it's what the recipe is |
| **Keywords / Tags** | Easy; must be merged with existing keywords | None | Photos (Smart Albums), Lightroom, Finder, digiKam. FastRawViewer doesn't show them | **Low** with prefixed keywords (`Recipe: …`), so re-runs remove only ours | Option (`-field keywords`): for searching and filtering |
| **Finder Tags (coloured)** | macOS file attribute, not photo metadata | `._` files on exFAT drives | Finder only; lost on import into Photos | Low | Not used |
| **Our own fields** (`fujitag:` XMP namespace) | Needs an ExifTool config defining the namespace; fujitag ships it | None | None: only ExifTool and fujitag read them | **None**: no one else writes there | Used as the exact, machine-readable record; can be skipped |

## Decisions

- R4. **Default `-write embedded`**: write into JPEG and HEIF files. This is what Apple Photos, Finder and Lightroom read, and FastRawViewer reads it too.
- R5. `-write sidecar`: write a sidecar instead, for JPEG and HEIF only, always named `DSCF1234.JPG.xmp` / `DSCF1234.HIF.xmp` (set FastRawViewer's *XMP files naming scheme* to match). Never `DSCF1234.xmp`, which would also apply to the RAF.
- R6. Writing into a file keeps its modification date (`exiftool -P`) and leaves no `_original` copies unless `-backup` is given.
- R7. **Which fields**: `-field` takes one or more of `description` (default), `title` and `keywords`, comma-separated (`-field description,keywords`). This is separate from `-write`, which says *where* (in the file or in a sidecar); every field can go in either place.
- R7a. **One place at a time.** fujitag removes its own recipe information from the places it isn't writing to, so a photo never carries two versions that can disagree:
  - From the fields not chosen: switching from `-field title` to `-field description` removes fujitag's title.
  - With `-write embedded`, it removes fujitag's description line, title, prefixed keywords and `fujitag:` fields from the photo's sidecars (`DSCF1234.JPG.xmp`, and `DSCF1234.xmp` if one exists).
  - With `-write sidecar`, it removes them from inside the JPEG/HEIF.
  - It also removes what the old `fuji-filmsim-to-xmp.command` script wrote: a Title in `DSCF1234.xmp` that is exactly a film simulation name, or a recipe title in the `Kodak Gold 200 · Classic Chrome` form. Nothing else.
  - Only fujitag's own parts are removed. Other text, keywords, ratings and labels stay, and a sidecar file is never deleted, even if nothing of ours is left in it.
  - `-no-cleanup` turns this off.

## Fields

- R8. **Description** (`-field description`, the default; `XMP-dc:Description`, JPEG also `IPTC:Caption-Abstract`): fujitag owns the lines starting with `Recipe:`, `Film Sim:` (or the older `Film Simulation:`) and `Settings:`. On a re-run it replaces them where they were and keeps any other text; new lines go at the end. If the description was empty, fujitag's lines are the whole description. If there is no XMP description, the IPTC caption is the starting text. With `-description-settings`, a second line with the abbreviated settings: `Settings: Classic Chrome · DR400 · H -1.5 S +0.5 · Color +3 · …`. Whether settings are written abbreviated or in full is a constant in the code (`internal/tag/output.go`): abbreviated for the description line, full for `fujitag:Settings`.
- R8a. **Title** (`-field title`; `XMP-dc:Title`, JPEG also `IPTC:ObjectName`): `Kodak Gold 200 (Classic Chrome)`, `≈ Kodak Gold 200 (Classic Chrome)` or `Velvia`. Written only when the title is empty or still holds the value fujitag wrote last time (known from the `fujitag:` fields, or by its form when those are switched off). `-force` overwrites any title.
- R9. **Keywords** (`-field keywords`): `Recipe: Kodak Gold 200` (for exact and partial matches; one per name when recipes are identical) and `Film Sim: Classic Chrome` in `XMP-dc:Subject` (JPEG also `IPTC:Keywords`), and `Recipe|Kodak Gold 200`, `Film Sim|Classic Chrome` in `XMP-lr:HierarchicalSubject`. The prefixes let a re-run replace them without touching your own keywords; the older `Film Simulation:` prefix is recognised too.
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
  | `Version` | the fujitag version that wrote them |

  The namespace is `https://github.com/rbscholtus/fujitag/ns/1.0/`, defined in an ExifTool config built into fujitag (`internal/tag/fujitag.config`; use it with `exiftool -config` to read the fields yourself). `Settings` records the photo's settings themselves, so they can be read without decoding the MakerNote again, and a later fujitag (or another tool) can re-match without the original camera data.
- R11. `XMP-xmp:MetadataDate` is set to the time of writing, so FastRawViewer prefers it over an older sidecar.

## Behaviour

- R12. `-dry-run` changes nothing and writes a CSV: file, film simulation, best recipe, score, the description that would be written, notes, the settings, and which fields of which files would change. The same CSV can be written during a real run with `-out`.
- R13. Re-running is safe and quick: files whose fields already have the right values are skipped.
- R14. ExifTool runs once to read and once to write (an argument file), not once per photo.
- R15. Works offline after the one-time scrape; only `fujitag scrape` uses the network.
- R16. The recipe list is personal: scraped pages and `recipes.json` stay on the user's machine and are never committed or published.

## Which apps read what

Based on the apps' documentation and user reports; to be checked on the Mac before release.

| App | Embedded in JPEG | Embedded in HEIF | JPEG sidecar | Shows |
|---|---|---|---|---|
| **FastRawViewer** | yes; uses the newer of embedded and sidecar (by `xmp:MetadataDate`) | only with *Preferences → XMP → Use XMP for HEIC/HEIF files* | yes | Description (XMP panel, Filmstrip tooltip). Seen on X-T5 files: when it shows a RAW+JPEG pair as one item, it shows the RAF and its sidecar, so fujitag's line (in the JPG) isn't visible; open the JPGs to see it |
| **Apple Photos** | yes, **at import only** | yes, at import | no | Caption and Keywords in the Info window only. Under the thumbnails it can show only the Title (*View → Metadata → Titles*), so use `-field title` to see the recipe in the grid |
| **Finder Get Info / Spotlight** | yes | yes | no | Description and Keywords in Get Info (the same text twice when both are written); not in Gallery view by default. Nothing for the RAF, as intended |
| **Lightroom Classic** | yes | yes (older versions used sidecars) | no (sidecars for raw files only) | Caption, Keywords |
| **digiKam** | yes | yes (with its ExifTool backend) | yes (`.JPG.xmp` naming) | Caption, Tags |

Apple Photos reads the file once, when you import it, and doesn't read it again. So run fujitag **before** importing, or (phase D) update photos already in the library through `osxphotos`.

## Phases

| Phase | Delivers | Status |
|---|---|---|
| A | `fujitag scrape`: recipes.json + report from Fuji X Weekly | done |
| B | Settings decoder, matcher, `-dry-run` CSV; checked on reference shots | done |
| C | Writing the chosen fields (description, title, keywords) and fujitag fields, and cleaning up the other places (R4–R11); replaces the old `fuji-filmsim-to-xmp.command` script | in progress: built and tested with ExifTool; to be checked in the apps |
| D | Apple Photos: update photos already in the library through `osxphotos` | later |
