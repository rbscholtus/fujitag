# Requirements

What fujitag must do, and why it writes metadata where it does. The matching rules are in [matching.md](matching.md); how to run it is in [usage.md](usage.md).

## Goal

For every Fujifilm photo in a folder tree, work out which film simulation recipe it was taken with and write that where photo apps show it:

- **Title:** `Kodak Gold 200 · Classic Chrome` for an exact match, `≈ Kodak Gold 200 · Classic Chrome` for a partial match, or just the film simulation (`Velvia`, `Acros+Ye`) when no recipe matches.
- **Description:** the settings, plus what differs on a partial match, e.g. `DR400 · H−1.5 S+0.5 · Color +3 · Sharp −2 · Clarity −2 · Grain Strong/Small · CCE Weak · FX Blue Off · WB Daylight +4R/−5B` and `differs: Clarity 0 (recipe −2)`.

The camera records every recipe setting in the Fujifilm MakerNote, but not the name you gave the custom setting, nor which C1–C7 slot was used. Recognising the recipe from its settings is the only way.

## File types

| Type | Extensions | Read settings | Write metadata into the file |
|---|---|---|---|
| JPEG | `.JPG`, `.JPEG` | yes | yes (XMP + IPTC) |
| HEIF | `.HIF` (what Fujifilm cameras write), `.HEIC`, `.HEIF` | yes | yes (XMP only; HEIF has no IPTC) |
| Fujifilm RAW | `.RAF` | yes | **never**: sidecar only |

- R1. Read the recipe settings from all three types with ExifTool (`exiftool -j -n`), in one pass over the folder tree.
- R2. Never change a RAF file.
- R3. Skip macOS `._*` files and hidden folders, which external drives collect.
- R4. A RAF and a JPEG/HEIF with the same base name are one shot: they get the same recipe and share a sidecar.

## Where to write: sidecar, embedded, or both

- R5. `--write sidecar` (default): an XMP sidecar next to the photo. Originals are untouched.
- R6. `--write embedded`: XMP (and, for JPEG, IPTC) inside JPEG and HEIF files. RAF files still get a sidecar.
- R7. `--write both`: both of the above.
- R8. Sidecar naming follows the app that reads it: `DSCF1234.xmp` (default; FastRawViewer, Lightroom, Bridge) or `DSCF1234.RAF.xmp` (`--sidecar-naming ext`; digiKam, darktable).
- R9. Updating a sidecar keeps everything else in it (ratings, labels, other apps' settings). Creating one writes only our fields.
- R10. Writing into a file keeps its modification date (`exiftool -P`) and doesn't leave `_original` copies unless `--backup` is given.

### Which apps read what

Based on the apps' documentation and user reports; to be checked on the Mac before release.

| App | RAF + sidecar | JPEG sidecar | JPEG embedded | HEIF embedded | Shows |
|---|---|---|---|---|---|
| **FastRawViewer** | yes | yes | yes | only with *Preferences → XMP → Use XMP for HEIC/HEIF files* | Title, Description (XMP panel; Filmstrip tooltip) |
| **Apple Photos** | no | no (unreliable) | yes, **on import** | yes, on import | Title, Caption, Keywords |
| **Finder Get Info / Spotlight** | no | no | yes | yes | Title, Description, Keywords |
| **Lightroom Classic** | yes | no | yes | yes (older versions used sidecars) | Title, Caption, Keywords |
| **digiKam** | yes (`ext` naming) | yes | yes | yes (with its ExifTool backend) | Title, Caption, Tags |

What this means in practice:

- **FastRawViewer**: sidecars are enough. If a JPEG has both, FastRawViewer uses the newer one (by `xmp:MetadataDate`), so fujitag sets that date on every write.
- **Apple Photos** reads metadata inside the file once, at import. It ignores sidecars and doesn't read files again after import. So: run `fujitag --write embedded` **before** importing, or (phase D) update photos already in the library through `osxphotos`. A RAF-only shot can only be updated in the library.
- **Lightroom Classic** uses sidecars for raw files only; for JPEG and HEIF it reads the metadata inside the file.
- **Finder** shows only embedded metadata.

So the usual choice is `--write both` for a RAF+JPEG/HEIF workflow that uses FastRawViewer and Apple Photos.

## Fields

- R11. Title → `XMP-dc:Title` (JPEG also `IPTC:ObjectName`).
- R12. Description → `XMP-dc:Description` (JPEG also `IPTC:Caption-Abstract`).
- R13. Optional keywords (`--keywords`): `Recipe: Kodak Gold 200` and `Film Simulation: Classic Chrome` in `XMP-dc:Subject` (JPEG also `IPTC:Keywords`), and `Recipe|Kodak Gold 200`, `Film Simulation|Classic Chrome` in `XMP-lr:HierarchicalSubject`. The prefixes make our keywords recognisable, so a re-run replaces them without touching your own keywords. In Apple Photos they make Smart Albums such as "Keyword is Recipe: Kodak Gold 200" possible.
- R14. Don't overwrite a Title or Description you wrote yourself: only write when the field is empty or holds a value fujitag wrote (recognised by its format). `--force` overrides this.
- R15. Set `XMP-xmp:MetadataDate` to the time of writing.

## Behaviour

- R16. `--dry-run` changes nothing and writes a CSV: file, film simulation, best recipe, score, differences, what would be written.
- R17. Re-running is safe and quick: files whose fields already have the right values are skipped.
- R18. ExifTool runs once to read and once to write (an argument file), not once per photo.
- R19. Works offline after the one-time scrape; only `fujitag scrape` uses the network.
- R20. The recipe list is personal: scraped pages and `recipes.json` stay on the user's machine and are never committed or published.

## Phases

| Phase | Delivers | Status |
|---|---|---|
| A | `fujitag scrape`: recipes.json + report from Fuji X Weekly | done; to be checked against the real site |
| B | Settings decoder, matcher, `--dry-run` CSV; checked on reference shots | next |
| C | Writing sidecars and embedded metadata (R5–R15); replaces the old `fuji-filmsim-to-xmp.command` script | |
| D | Apple Photos: update photos already in the library (Title/Caption/Keywords) through `osxphotos` | later |
