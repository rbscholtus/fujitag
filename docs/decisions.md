# Decisions

The main design choices, why they were made, and what else was considered. The rules themselves are in [requirements.md](requirements.md) and [matching.md](matching.md); this file is the reasoning, for review and for discussing changes. Newest decisions first within each section. When a decision changes, edit its entry and note what it replaced.

## Contents

- [Contents](#contents)
- [What is recorded, and where](#what-is-recorded-and-where)
  - [D1. The label means the camera's settings when the shot was taken (2026-12-13)](#d1-the-label-means-the-cameras-settings-when-the-shot-was-taken-2026-12-13)
  - [D2. Never write into a RAF file (2026-12-13)](#d2-never-write-into-a-raf-file-2026-12-13)
  - [D3. Each file its own sidecar: `DSCF1234.RAF.xmp` (2026-12-21)](#d3-each-file-its-own-sidecar-dscf1234rafxmp-2026-12-21)
  - [D4. Where: `-write both` by default, `jpeg` or `sidecar` as options (2026-12-13)](#d4-where--write-both-by-default-jpeg-or-sidecar-as-options-2026-12-13)
  - [D5. Which fields: title, description and keywords by default (2026-12-13)](#d5-which-fields-title-description-and-keywords-by-default-2026-12-13)
  - [D5a. The description starts with the recipe; settings on their own line (2026-12-16)](#d5a-the-description-starts-with-the-recipe-settings-on-their-own-line-2026-12-16)
  - [D6. Never overwrite what the user wrote (2026-12-12)](#d6-never-overwrite-what-the-user-wrote-2026-12-12)
  - [D7. fujitag's own XMP fields (2026-12-12)](#d7-fujitags-own-xmp-fields-2026-12-12)
  - [D8. One place at a time; empty sidecars are deleted (2026-12-13)](#d8-one-place-at-a-time-empty-sidecars-are-deleted-2026-12-13)
  - [D9. Keep the file's Modified date (2026-12-13)](#d9-keep-the-files-modified-date-2026-12-13)
  - [D10. Abbreviated settings in the description, full settings in `fujitag:Settings` (2026-12-13)](#d10-abbreviated-settings-in-the-description-full-settings-in-fujitagsettings-2026-12-13)
  - [D11a. "Like" for a partial match (2026-12-13)](#d11a-like-for-a-partial-match-2026-12-13)
  - [D11. "Film Sim" rather than "Film Simulation" (2026-12-13)](#d11-film-sim-rather-than-film-simulation-2026-12-13)
- [Matching](#matching)
  - [D12. A RAW+JPEG pair is matched once (2026-12-13)](#d12-a-rawjpeg-pair-is-matched-once-2026-12-13)
  - [D13. X-Trans IV recipes on X-Trans V cameras (2026-12-13)](#d13-x-trans-iv-recipes-on-x-trans-v-cameras-2026-12-13)
  - [D14. HDR shots count DR as a normal difference (2026-12-13)](#d14-hdr-shots-count-dr-as-a-normal-difference-2026-12-13)
  - [D14a. D-Range Priority switched on counts as one difference (2026-12-13)](#d14a-d-range-priority-switched-on-counts-as-one-difference-2026-12-13)
  - [D15. The film simulation must match; near misses are only noted (2026-12-12)](#d15-the-film-simulation-must-match-near-misses-are-only-noted-2026-12-12)
- [Recipe list](#recipe-list)
  - [D16. Scrape Fuji X Weekly for personal use only (2026-12-12)](#d16-scrape-fuji-x-weekly-for-personal-use-only-2026-12-12)
- [Program and releases](#program-and-releases)
  - [D17. fujitag's files are in `~/.fujitag`; the article lists are the user's (2026-12-16)](#d17-fujitags-files-are-in-fujitag-the-article-lists-are-the-users-2026-12-16)
  - [D18. A new version alone doesn't rewrite photos (2026-12-16)](#d18-a-new-version-alone-doesnt-rewrite-photos-2026-12-16)
  - [D19. `-h` shows the everyday flags, `-help-all` all of them (2026-12-16)](#d19--h-shows-the-everyday-flags--help-all-all-of-them-2026-12-16)
  - [D20. `fujitag recipes` exports recipes.json as CSV, one row per variant (2026-12-23)](#d20-fujitag-recipes-exports-recipesjson-as-csv-one-row-per-variant-2026-12-23)
  - [D21. Export to pratik's Film Recipes app as a console snippet; text export (2026-12-25)](#d21-export-to-pratiks-film-recipes-app-as-a-console-snippet-text-export-2026-12-25)
  - [D22. The pratik export has the recipes that work on X-Trans V (2026-12-25)](#d22-the-pratik-export-has-the-recipes-that-work-on-x-trans-v-2026-12-25)
  - [D23. A setting given per sensor makes a variant per sensor (2026-12-25)](#d23-a-setting-given-per-sensor-makes-a-variant-per-sensor-2026-12-25)
  - [D24. The pratik import replaces by name and skips identical built-ins (2026-12-25)](#d24-the-pratik-import-replaces-by-name-and-skips-identical-built-ins-2026-12-25)
  - [D25. Authors and descriptions come from the user's AI agent (2026-12-25)](#d25-authors-and-descriptions-come-from-the-users-ai-agent-2026-12-25)

## What is recorded, and where

### D1. The label means the camera's settings when the shot was taken (2026-12-13)

**Decision.** A recipe label describes the settings the camera used for the shot, so it applies to the JPEG/HEIF and to the RAF of the same shot alike.

**Why.** The RAF records the same settings as its JPEG in its MakerNote, and its embedded preview shows the film simulation look. A camera-converted JPEG (RAW conversion in the camera, new file number) carries its own settings and gets its own label; the RAF's preview keeps the original look. Tested on an X-T5: DSCF0144.RAF (Provia) converted to Reala Ace became DSCF0145.JPG, and the RAF's preview stayed Provia.

**Replaces.** The first rule (2026-12-12) was "only processed images get a recipe": the RAF was left out because the look isn't applied to its raw data. In practice that left FastRawViewer, which shows a RAW+JPEG pair as the RAF, without the recipe.

### D2. Never write into a RAF file (2026-12-13)

**Decision.** RAF files are read but never modified or deleted. A RAF gets the recipe in a sidecar.

**Why.** Original raw files stay byte-for-byte untouched; backups don't re-copy 40–80 MB per photo; Lightroom and most raw editors ignore text embedded in a RAF and read the sidecar anyway; a bug can damage a small text file, not an original.

**Considered.** Writing into the RAF (ExifTool can): the label would travel with the file, which suits RAF-only shooters, but the costs above outweigh that.

### D3. Each file its own sidecar: `DSCF1234.RAF.xmp` (2026-12-21)

**Decision.** A RAF's sidecar is named after the whole file name, `DSCF1234.RAF.xmp`; a JPEG/HEIF's, written only with `-write sidecar` when there is no RAF, is `DSCF1234.JPG.xmp`. FastRawViewer's *XMP files naming scheme* must be `Filename.ext.xmp`. A shared `DSCF1234.xmp` from earlier versions is renamed to the new name while it's written, so the user's ratings and labels come along; if the new name already exists, the old file is only cleaned, and a warning says to merge them by hand.

**Why.** Since macOS 27.3, Apple Photos refuses a RAW+JPEG pair when a `DSCF1234.xmp` is next to it ("Cannot Import Item … DSCF1234.XMP: Unknown error"), even when only the JPEG and RAF are dragged in, and whatever the sidecar holds: also one written by Apple's own ImageIO with only a title, or one with only a FastRawViewer rating. A JPEG or a RAF alone with that sidecar imports, and so does a pair with `DSCF1234.RAF.xmp` and `DSCF1234.JPG.xmp` next to it (checked 2026-12-21; Photos still doesn't read sidecars). With FastRawViewer set to `Filename.ext.xmp`, a pair shows the recipe from `DSCF1234.RAF.xmp` and its ratings are saved there (checked), so FastRawViewer no longer makes `DSCF1234.xmp` files either. The label still applies to the RAF and the JPEG alike (D1): FastRawViewer shows a pair as its RAF, and a JPEG with the XMP inside it.

**Considered.** Keeping `DSCF1234.xmp` and moving sidecars aside before every import into Photos: a manual step, and FastRawViewer's own sidecars would still block Photos. No sidecar for pairs: FastRawViewer would no longer show the recipe for a pair, and its ratings would still block Photos. Leaving old sidecars in place with a warning: they keep blocking Photos, and FastRawViewer no longer finds the ratings in them. **Against:** Lightroom Classic reads only `DSCF1234.xmp`, so it no longer shows the recipe for a RAF (not used here). darktable and digiKam use the `.ext.xmp` naming too.

**Replaces.** One shared sidecar `DSCF1234.xmp` per shot (2026-12-13 to v0.1.0-rc.1), chosen because FastRawViewer and Lightroom use that name for a pair. Before that, `DSCF1234.JPG.xmp` was the only allowed sidecar, to keep the recipe off the RAF (the old D1).

### D4. Where: `-write both` by default, `jpeg` or `sidecar` as options (2026-12-13)

**Decision.**

| `-write` | JPEG/HEIF | RAF |
|---|---|---|
| `both` (default) | in the file | `DSCF1234.RAF.xmp`, only when there is a RAF |
| `jpeg` | in the file | nothing; fujitag's parts removed from `DSCF1234.RAF.xmp` |
| `sidecar` | not touched | `DSCF1234.RAF.xmp`; for a JPEG without a RAF, `DSCF1234.JPG.xmp` |

**Why.** The JPEG/HEIF must carry it inside, because Apple Photos and Finder read only that, and it travels with copies and exports. The sidecar is only needed for apps that show the RAF (FastRawViewer for pairs, Lightroom), so it's written only when there is a RAF. Switching modes moves the information: see D8.

**Replaces.** `-write embedded` (default) and `-write sidecar` (`.JPG.xmp`), 2026-12-12.

### D5. Which fields: title, description and keywords by default (2026-12-13)

**Decision.**

- **Title**: the file name and the recipe: `DSCF0001 - Kodak Gold 200 (Classic Chrome)`, `DSCF0001 - Like Kodak Gold 200 (Classic Chrome)`, or `DSCF0001 - Sepia`.
- **Description**: the recipe, what differs for a partial match, and the settings, each on its own line: see D5a.
- **Keywords**: `Recipe: Kodak Gold 200` and `Film Sim: Classic Chrome` (also as `Recipe|…`, `Film Sim|…` hierarchical keywords).

Any of the three can be left out with `-field`.

**Why.** Checked on a Mac: Apple Photos can show only the title under its thumbnails (caption and keywords only in the Info window); FastRawViewer shows title and description; Finder Get Info shows description and keywords. So the recipe goes where it's seen at a glance, and the settings, which are longer, go in the description. Keywords make smart albums and search work. Since the recipe is now the title, the partial match's differences moved into the description. The title starts with the file name because Apple Photos shows the file name when there is no title, and replacing it lost that (checked).

**Considered.** A title without the file name (briefly, 2026-12-13). Recipe in the description (the first default, 2026-12-12): invisible in the Photos grid. Finder Tags, the only text Finder's Gallery view shows: not used, because every recipe would become a sidebar tag, exFAT drives get `._` files, and the tags don't reach Photos or other computers.

### D5a. The description starts with the recipe; settings on their own line (2026-12-16)

**Decision.** `Recipe: Kodak Gold 200 (Classic Chrome)`, then `Settings: DR400 · H -1.5 S +0.5 · …`. A partial match has `Recipe: Like …` and `Differs: …` before the settings. Without a recipe the first line is `Film Sim: Velvia`. The film simulation isn't repeated in the settings.

**Why.** Apple Photos on the iPhone doesn't show the title, so the recipe was visible nowhere there. The name comes first, so it stays visible if an app cuts the text off; `Differs` comes before the settings because it explains the "Like".

**Considered.** One line, `Recipe: Kodak Gold 200 - Classic Chrome · DR400 · …`: shorter, but harder to read. The whole title in the description: repeats the file name, and the recipe isn't first.

**Replaces.** `Recipe:` followed by the settings, without the recipe's name (2026-12-13, up to v0.1.0-rc.1). It also said `Recipe: Velvia · …` for a photo without a recipe. Photos tagged before change on the next run.

### D6. Never overwrite what the user wrote (2026-12-12)

**Decision.** fujitag only adds, replaces or removes its own, recognisable parts: description lines starting with `Recipe:`, `Film Sim:`, `Differs:` or `Settings:` (and `Film Simulation:` from earlier versions), keywords with its prefixes, a title it wrote itself (known from the `fujitag:` fields, or by its form), and the `fujitag:` fields. A title the user typed is kept unless `-force` is given; the recipe is then still in the keywords.

### D7. fujitag's own XMP fields (2026-12-12)

**Decision.** The exact result goes into `fujitag:` XMP fields (namespace `https://github.com/rbscholtus/fujitag/ns/1.0/`): film simulation, recipe, variant, match, score, differences, recipe URL, the full settings and the fujitag version. On by default; `-no-fujitag-fields` skips them.

**Why.** No other app writes there, so they're a safe, machine-readable record: a later run knows what it wrote, and the full settings allow re-matching without decoding the camera data again. `fujitag:Settings` is in Fuji X Weekly's article form, which fujitag's own parser reads back.

### D8. One place at a time; empty sidecars are deleted (2026-12-13)

**Decision.** fujitag removes its own information from the places and fields it isn't writing to (other mode, fields not chosen, sidecars it doesn't write to, the old script's title), so a photo never carries two versions that disagree. A sidecar with nothing else left in it (only ExifTool's toolkit note, dates and FastRawViewer's `SidecarForExtension`) is deleted; one with a rating, label or keyword of the user's stays. Only `.xmp` files are ever deleted or renamed (D3). `-no-cleanup` turns this off.

**Replaces.** Sidecars were never deleted (2026-12-12), which left empty files behind after switching modes.

### D9. Keep the file's Modified date (2026-12-13)

**Decision.** Writing keeps the file's modified date (ExifTool `-P`), and sets `xmp:MetadataDate` so apps that compare embedded and sidecar metadata see the newer one.

**Why.** Finder sorting by date and the shooting order stay intact; only text was added, not the picture. **Against:** a sync or backup tool that compares only dates could skip a changed file; rare, because the file size changes too and macOS still updates the change time. A flag to update the date can be added if a tool misses changes.

### D10. Abbreviated settings in the description, full settings in `fujitag:Settings` (2026-12-13)

**Decision.** Chosen by constants in `internal/tag/output.go` (`DescriptionSettingsStyle`, `SettingsFieldStyle`), not by flags.

**Why.** The abbreviated form is much easier to read in an Info window; the full form is parseable. Few users would change this, so it isn't worth a flag.

### D11a. "Like" for a partial match (2026-12-13)

A partial match's title reads `DSCF0174 - Like Kodak Gold 200 (Classic Chrome)`. The `≈` sign used before wasn't clear enough. "Like" is short, so the recipe name still fits under a Photos thumbnail; "Similar to" was clearer but longer, `~` or an asterisk shorter but cryptic. Titles with `≈` from earlier runs are still recognised and replaced.

### D11. "Film Sim" rather than "Film Simulation" (2026-12-13)

Shorter in titles and keywords; the old form is still recognised and replaced.

## Matching

### D12. A RAW+JPEG pair is matched once (2026-12-13)

The pair is matched on the JPEG/HEIF (their settings are identical; checked on 45 X-T5 pairs), and both files get the same result. A RAF without a JPEG is matched from its own settings.

### D13. X-Trans IV recipes on X-Trans V cameras (2026-12-13)

**Decision.** For a photo from an X-Trans V camera, an X-Trans IV recipe using Classic Chrome, Classic Negative, Eterna or Eterna Bleach Bypass also matches with Color Chrome FX Blue one step lower (Strong → Weak, Weak → Off). Both the published and the adapted settings give an exact match. Not applied when the recipe has its own X-Trans V version. The variant is recorded as `X-Trans IV, adapted for X-Trans V`.

**Why.** Fuji X Weekly advises exactly this adaptation on its X-Trans V recipe page and in several articles, because blue renders deeper on X-Trans V with those film simulations. Users set up their custom settings that way (e.g. NPS 160 Pulled on an X-T5).

**Considered.** Treating an unadapted X-Trans IV recipe on an X-T5 as only partial: rejected, because the settings are exactly the published recipe; the label is about settings, not the resulting colours.

### D14. HDR shots count DR as a normal difference (2026-12-13)

HDR mode records DR800, which no recipe uses, so an HDR shot is at best a partial match (1 point). The dry-run note says it was HDR.

### D14a. D-Range Priority switched on counts as one difference (2026-12-13)

D-Range Priority replaces DR, highlight and shadow: the camera then records no DR and tones of 0. Switching it on for a recipe without it would otherwise cost the tone differences as well (4 points for Kodak Gold 200's H −1.5 S +0.5), and the shot got no recipe at all. Found with DSCF0174 (Kodak Gold 200 settings, D-Range Priority Strong). Now it costs 1 point, like any single setting changed, so the shot is `Like Kodak Gold 200`, with `Differs: D-Range Priority Strong (recipe off: DR400, H -1.5 S +0.5)`.

### D15. The film simulation must match; near misses are only noted (2026-12-12)

A photo with all of a recipe's settings but another film simulation (e.g. a C slot used after changing the film simulation in the Q menu) gets no recipe. The dry-run CSV notes the near miss so it can be spotted; it is never written to the photo.

## Recipe list

### D16. Scrape Fuji X Weekly for personal use only (2026-12-12)

The recipe list is built from the X-Trans V and X-Trans IV listings on fujixweekly.com, politely (few requests, 3 s apart, cached), and stays on the user's machine. Scraped pages and `recipes.json` are never committed or published. Recipes published for several sensors are stored once, with a variant per sensor.

**Considered.** Reading the Fuji X Weekly app's data or publishing a shared recipe database: rejected, as that content isn't ours to redistribute.

## Program and releases

### D17. fujitag's files are in `~/.fujitag`; the article lists are the user's (2026-12-16)

**Decision.** The recipe list, report, saved pages and the two article lists are in `~/.fujitag`. `fujitag scrape` creates `extra-urls.txt` and `skip-urls.txt` there with defaults if they are missing, says so, and never changes them again.

**Why.** The program can be anywhere and run from any folder. The user can see and edit exactly what is applied: emptying a list turns it off, deleting it brings the defaults back.

**Considered.** Defaults built into the program and always applied, with the user's lists added to them: new defaults would reach everyone, but it would be hidden behaviour the user can't see or switch off.

**Replaces.** All files were in the current folder, and a missing article list was ignored without a message, so running fujitag from another folder lost the defaults.

### D18. A new version alone doesn't rewrite photos (2026-12-16)

**Decision.** `fujitag:Version` is only updated when something else in the file changes, or when the file has none.

**Why.** Otherwise every update of fujitag would rewrite every tagged photo, and backups would copy them all again, without changing anything a user sees.

### D19. `-h` shows the everyday flags, `-help-all` all of them (2026-12-16)

**Decision.** `fujitag tag -h` and `scrape -h` list only the flags most people need and point to `-help-all`, which adds the rest under "Advanced flags". All flags work either way.

**Why.** `tag` has 13 flags and `scrape` 10, and most are rarely needed. Which flags can go altogether (probably `-threshold` and `-gap`) is decided after the test phase.

**Considered.** `-hh` (short, but unusual); one list in two groups (still long); a settings file in `~/.fujitag` (more to build, and a forgotten setting can surprise).

### D20. `fujitag recipes` exports recipes.json as CSV, one row per variant (2026-12-23)

**Decision.** `fujitag recipes` writes the recipes in `recipes.json` as CSV, one row per variant and one column per setting, to standard output or `-out FILE`. Numbers are written without a sign, missing settings are empty, alternatives are joined with ` or `.

**Why.** To compare recipes in a spreadsheet. Reading `recipes.json` gives the same list `tag` matches against, with name corrections, the skip list and merging applied, and needs no requests (`scrape -offline` refreshes it from the cache). One row per variant hides nothing: the X-Trans IV and V versions of a recipe often differ.

**Considered.** Parsing the cached pages directly (a raw list, without corrections or merging); one row per recipe with only its newest variant (loses the older versions); an aligned terminal table as well (about 24 columns wide, unreadable in a terminal); filter flags (the spreadsheet filters).

**Replaces.** Nothing; the scrape report's table shows only name, film simulation, sensors and article links.

### D21. Export to pratik's Film Recipes app as a console snippet; text export (2026-12-25)

**Decision.** `fujitag recipes -format pratik` writes a JavaScript snippet that the user pastes once into the browser console on pratik's [Film Recipes](https://pratik2358.github.io/fuji-recipes/) page. It adds the recipes to the app's "My recipes" (the `fr.mine` key in `localStorage`, a JSON array of the app's recipe objects), replaces those with an id starting with `fujitag-` and keeps the user's own (changed by D24), then reloads the page. By default only X-Trans V and IV variants were exported (`-sensor`; changed by D22). Each setting gets its first value; alternatives and D-Range Priority go in the description (with an author and a description of its own since D25). X-Trans IV variants get the X-Trans V adaptation (FX Blue one step lower, as in matching; the rule now lives in `recipe.AdaptForXTransV`), because the app writes to X-Trans V cameras; the description says so. `-format text` writes every variant as a `Label: value` block, as published, with alternatives as `first (or b, c)`; one block is what the app's **Paste recipe** reads.

**Why.** The app's Paste recipe box reads one recipe per paste and needs a Save each time, and its share links carry one recipe each: not workable for 277 variants. My recipes are read from `localStorage` when the page loads, so writing there is the only way to add many at once without changing the app. Stable ids make a re-import replace rather than duplicate. The `-sensor` filter (D20 left filtering to the spreadsheet) is needed because the app has no sensor field and older X-Trans III recipes would only clutter it. The export was checked against the app's own `parseRecipeText` and `normalizeRecipe`: every text block reads to the same values as the snippet's JSON, and no value is clamped.

**Considered.** Pasting JSON into DevTools' Application tab (replaces the user's own recipes too, and is fiddlier); a bookmarklet (too long for a bookmark); asking pratik for a bulk import or an import file (nicer, possible later; the snippet works now); writing the X-Trans IV values unadapted (they'd look too blue on X-Trans V, the cameras the app mostly serves); adapting the text export too (it's also a record of the published recipe).

**See also.** [camera-transfer.md](camera-transfer.md): how recipes get onto a camera, and the other tools that do it.

**Replaces.** Nothing; adds to D20.

### D22. The pratik export has the recipes that work on X-Trans V (2026-12-25)

**Decision.** Without `-sensor`, `fujitag recipes -format pratik` exports, per recipe, its X-Trans V variants if it has any; otherwise its X-Trans IV variants that work on X-Trans V as published or with FX Blue one step lower (`recipe.XTransVVariants`). Left out: the X-Trans IV versions of recipes that have an X-Trans V version, and X-Trans IV recipes with Classic Chrome, Classic Negative, Eterna or Eterna Bleach Bypass whose FX Blue is Off or not given. On the recipe list of 2026-12-25 that's 213 entries instead of 277: 87 X-Trans V, 61 X-Trans IV as published, 65 adapted; 24 older X-Trans IV versions and 40 X-Trans IV recipes left out. The description of an X-Trans IV recipe says whether it works as published or was adapted.

**Why.** The app is used with X-Trans V cameras, and recipes that can't be used well there only clutter its list. The author's own X-Trans V version of a recipe replaces the X-Trans IV one. Fuji X Weekly converts in the other direction by raising FX Blue one step ("set Color Chrome FX Blue to Weak instead of Off, since X-Trans V cameras render blue more deeply on some film simulations"), so from Off there's no step down. The user reviewed the 40 left out (among them Kodak Gold v2, Bright Kodak and the X-T30 Kodak Portra recipes) and chose to drop them all.

**Considered.** Keeping X-Trans IV versions next to the X-Trans V one when they work too (two near-identical entries per recipe); keeping the 40 as "close enough" (bluer than intended); a per-recipe list of exceptions (possible later, if a dropped recipe is missed).

**Replaces.** D21's default of all X-Trans V and IV variants.

### D23. A setting given per sensor makes a variant per sensor (2026-12-25)

**Decision.** A setting line with a value per sensor, `Color Chrome FX Blue: Strong (X-Trans IV), Weak (X-Trans V)` or `Strong — Weak for X-Trans V`, gives one variant per sensor, each with its own value and the recipe's other settings (`recipe.Block.PerSensor`, `scrape.variantsFrom`). A sensor the article names but the line doesn't keeps all values as alternatives. Camera models in brackets count for their sensor; the dash form only for a sensor generation.

**Why.** The values were stored as alternatives, losing which belongs to which sensor. Exports picked the first, which was the X-Trans IV value for 4 of the 7 recipes (Classic Color, Eterna Summer, Expired ECN-2 100T, Kodak Royal Gold 400 got FX Blue Strong for X-Trans V instead of Weak), and matching accepted the other sensor's value as exact. As variants, matching, the text export and the X-Trans V selection (D22) each see the right value. On the recipe list of 2026-12-25: 8 recipes gain a variant (277 → 285 variants); XPro gets an X-Trans III variant without Color Chrome Effect.

**Considered.** Keeping alternatives and recording the sensors next to each value (a new recipes.json field for a handful of recipes; every consumer would need to know it); fixing only the export (matching and the text export stay wrong).

**Replaces.** Per-sensor values read as alternatives.

### D24. The pratik import replaces by name and skips identical built-ins (2026-12-25)

**Decision.** The snippet compares names as `recipe.NameKey` does (case, quotes, dashes and spaces ignored). A recipe in My recipes with the name of one being imported is replaced, also one the user made; earlier fujitag imports are removed as before. A recipe the app has built in (`popular.js`, `recipes.js`, read from the page) with the same name and exactly the same settings, compared with the app's own `normalizeRecipe` and leaving out ISO and exposure, is skipped. The snippet first saves My recipes under `fujitag.backup`; the header and usage.md give the one line that restores it. On 2026-12-25: 213 exported, 34 skipped as identical, 179 imported; Reggie’s Portra (adapted for X-Trans V) is shown next to the built-in one.

**Why.** After the first import every one of the app's 35 popular recipes was listed twice, three of them under names that differ only in the apostrophe. The user wants an import to override what's there by name. Built-in recipes are part of the app's code and always shown (`allRecipes()`), so they can't be overridden; skipping ours when it's identical removes the duplicate without losing a different version, which the user asked to see.

**Considered.** Skipping ours whenever a built-in has the name (loses our version when it differs); keeping both always (the duplicates the user saw); keeping the user's own recipe with the same name (the user chose replacing).

**Replaces.** D21's replacement by id only, which kept the user's recipes with the same name and duplicated built-ins.

### D25. Authors and descriptions come from the user's AI agent (2026-12-25)

**Decision.** `fujitag scrape` ends with a prompt for the user's own AI agent. `fujitag describe` gives the agent instructions and the next recipes without details; `fujitag describe -import` checks the answers and saves them all or not at all. They are stored in a `details` list in `recipes.json`, by article URL and recipe name, apart from the recipes. The pratik export puts the author in the app's `by` and starts the app's `description` with the description, followed only by the notes on X-Trans V adaptation, D-Range Priority and alternatives; the sensor and "imported with fujitag" are left out then. Descriptions are at most 300 characters, in the agent's own words.

**Why.** Who made a recipe and what it looks like is in the article's running text, in no fixed form, which an agent reads well and the parser can't. With a command, the agent works in batches, can stop and go on later, and can't damage the settings. Scraping rebuilds the recipes, and with `-limit` only some of them, so details stored inside them would be lost. Own words, because the articles are Fuji X Weekly's work (D16).

**Considered.** The agent editing `recipes.json` itself (less code, but a mistake could change settings or break the file); a separate details file (another file to keep, and a scrape needed afterwards); fujitag calling an AI service (needs an API key, and a dependency for an optional extra); keeping all of fujitag's notes after the description (longer cards) or none (hides that a recipe was adapted). CSV and text exports don't have the author and description; they can be added when wanted.

**Replaces.** For described recipes, D21's description of only fujitag's notes. The app's author was empty.

### D26. Tags from a fixed list, chosen by the AI agent (2026-12-25)

**Decision.** `fujitag describe` also asks the agent for 1 to 4 tags per recipe (it asks for 2 to 4), most fitting first, from a fixed list of 16 (`recipe.Tags`): light `daylight`, `overcast`, `sunset`, `indoor`, `night`; subject `portrait`, `landscape`, `street`, `everyday`; look `warm`, `cool`, `vivid`, `soft`, `contrast`, `vintage`, `cinematic`. They are stored with the author and description in `details`. An import rejects other words. Recipes described before tags existed are listed again, and an entry with only tags keeps their author and description. The pratik export writes the app's tags as `color`/`bw`, then these; it no longer adds a `fujitag` tag.

**Why.** Film Recipes finds recipes by tag: its Daylight, Indoor, Night, Portrait and Vintage filters match a tag exactly, search covers tags, and a card shows the first three after `color`. Fuji X Weekly's own WordPress tags are search terms (film simulation, camera, brand) and say nothing about mood; when a recipe suits is in the article text, which the agent already reads for the description. A fixed list keeps the filters and search consistent: the five filter words are spelled as in the app, the others are words the app's own recipes use, plus `landscape`. The `fujitag` tag is dropped: it took a card slot, and a version of the app with a button for every tag would show it as a button that does the same as **My recipes**. Imports are still recognised by their id (`fujitag-…`).

**Considered.** Deriving tags from the settings (low Kelvin → indoor, red shift → warm: can't tell portrait from landscape, and guesses mood wrong); free tags from the agent (inconsistent words, no filter matches); decade tags such as `seventies` (`vintage` covers them); `neutral`, `pastel`, `architecture` from the app's recipes (rare; `soft` covers pastel).

**Replaces.** The pratik export's tags `color`/`bw` and `fujitag`.

