# Matching a photo to a recipe

How fujitag decides which recipe a photo was taken with (`internal/photo` decodes, `internal/match` matches). The settings come from the Fujifilm MakerNote, read with `exiftool -j -n -G1`; the recipes from `recipes.json` (an `overrides.json` for local fixes is planned).

## Contents
- [Matching a photo to a recipe](#matching-a-photo-to-a-recipe)
  - [Contents](#contents)
  - [Settings compared](#settings-compared)
  - [Score](#score)
  - [Variants and sensors](#variants-and-sensors)
  - [Result](#result)
  - [Verification plan](#verification-plan)

## Settings compared

| Setting | ExifTool tag (`-n`) | Kind | Notes |
|---|---|---|---|
| Film simulation | `FilmMode`, `Saturation` | must match | `FilmMode`: 0x000 Provia, 0x120 Astia, 0x200/0x400 Velvia, 0x500 Pro Neg. Std, 0x501 Pro Neg. Hi, 0x600 Classic Chrome, 0x700 Eterna, 0x800 Classic Negative, 0x900 Eterna Bleach Bypass, 0xa00 Nostalgic Neg., 0xb00 Reala Ace. B&W sims are stored in `Saturation` (0x300–0x303 Monochrome, 0x310 Sepia, 0x500–0x503 Acros; filters R, Ye, G). B&W codes confirmed on X-T5 files; `FilmMode` is then missing |
| White balance mode | `WhiteBalance` (FujiFilm group, not EXIF's) | category | 0 Auto, 1 Auto White Priority, 2 Auto Ambience Priority, 0x100 Daylight, 0x200 Shade, 0x300–0x302 Fluorescent 1–3, 0x400 Incandescent, 0x600 Underwater, 0xff0 Kelvin. Kelvin: also `ColorTemperature` |
| WB shift red, blue | `WhiteBalanceFineTune` | steps | `"red blue"`, ×20 (`"80 -100"` is R+4 B−5). Only compared when the WB mode matches: Fuji keeps a separate shift per WB mode |
| Highlight, shadow | `HighlightTone`, `ShadowTone` | steps of 0.5 | Stored inverted and ×16 (−16 = +1, 24 = −1.5); confirmed on X-T5 files |
| Color | `Saturation` | steps | 0 = 0, 0x80 +1, 0x100 +2, 0xc0 +3, 0xe0 +4, 0x180 −1, 0x400 −2, 0x4c0 −3, 0x4e0 −4 |
| Sharpness | `Sharpness` | steps | 0 −4, 1 −3, 2 −2, 0x82 −1, 3 0, 0x84 +1, 4 +2, 5 +3, 6 +4 |
| Noise reduction | `NoiseReduction` (0x100e) | low weight | 0x2e0 = −4, which nearly every recipe uses |
| Clarity | `Clarity` | steps | Stored ×1000 |
| Grain | `GrainEffectRoughness`, `GrainEffectSize` | category | 0 Off, 32 Weak, 64 Strong; 16 Small, 32 Large. Size isn't compared when grain is off |
| Color Chrome Effect, FX Blue | `ColorChromeEffect`, `ColorChromeFXBlue` | category | 0 Off, 32 Weak, 64 Strong |
| Dynamic range | `DynamicRangeSetting`, `DevelopmentDynamicRange` | category | `DynamicRangeSetting` 0 is Auto (the actual DR then changes per shot, so only "Auto" is compared); otherwise `DevelopmentDynamicRange` gives 100, 200, 400. HDR mode (`PictureMode` 0x30) records 800; that counts as an ordinary DR difference, so an HDR shot can be at best a partial match |
| D-Range Priority | `DRangePriority`, `DRangePriorityAuto` | category | Confirmed on X-T5 files: `DRangePriority` 0 is Auto; 1 is Weak or Strong, given as `DRangePriorityAuto` 1 Weak, 2 Strong (ExifTool's Auto/Fixed tag names look swapped, so both are read). Tag missing = Off. With D-Range Priority on, the camera records no DR and highlight/shadow 0. When the photo and the recipe both use it, it is compared as a category; when only one of them does, that is **one** difference (1 point, e.g. `D-Range Priority Strong (recipe off: DR400, H -1.5 S +0.5)`) and DR, highlight and shadow aren't compared, so a recipe shot with D-Range Priority switched on is still a partial match |
| Monochromatic colour | `BWAdjustment`, `BWMagentaGreen` | steps | B&W recipes only; 0 confirmed on X-T5 files (Acros and Monochrome; Sepia has no tag), other values assumed to be the steps |
| ISO, exposure compensation | | ignored | They change per shot |

A setting the recipe doesn't specify is not compared. A recipe that lists alternatives ("FX Blue Weak or Off") accepts any of them.

## Score

The score is the sum of the differences between the photo and a recipe:

- Numeric settings: 1 point per step. Highlight and shadow: 1 point per half step. Example: Clarity 0 vs −2 = 2 points.
- Category mismatch (grain, Color Chrome, FX Blue, DR, D-Range Priority): 1 point.
- White balance mode: a flat 2 points, and the WB shift is then not compared, because switching WB mode in the field also swaps in that mode's shift. Switching between Auto, Auto White Priority and Auto Ambience Priority costs 1 point. Same mode: 1 point per step of shift, and 1 point for another Kelvin temperature.
- Noise reduction: a flat 0.5 points when it differs.

## Variants and sensors

A recipe can have several variants, one per sensor generation it was published for (see [recipes.md](recipes.md)). The photo's camera model, read from its metadata, gives its sensor generation.

- A recipe's score is the score of its **best-matching variant**. Variants of one recipe never compete with each other: the "clearly ahead" rule below only compares different recipes.
- Ties between recipes: prefer the recipe whose best variant is for the photo's sensor.
- A variant that doesn't specify a setting the photo's camera has (an X-Trans III recipe has no FX Blue, grain size or Clarity) can give at most a partial match, never an exact one. Otherwise sparse old recipes would "exactly" match many photos.
- Sensors are not a filter: an X-Trans IV recipe used unchanged on an X-T5 still matches.
- **X-Trans V adaptation.** Blue renders deeper on X-Trans V with Classic Chrome, Classic Negative, Eterna and Eterna Bleach Bypass, so Fuji X Weekly advises using an X-Trans IV recipe on an X-Trans V camera with Color Chrome FX Blue one step lower (Strong → Weak, Weak → Off). For a photo from an X-Trans V camera, an X-Trans IV variant with one of those film simulations is therefore also compared with FX Blue one step lower, and the better of the two counts. Both the published and the adapted settings give an exact match. Not applied when the recipe has its own X-Trans V variant, or when FX Blue is already Off. The variant is then recorded as `X-Trans IV, adapted for X-Trans V`, and the dry-run note says so. `fujitag recipes -format pratik` uses the same rule (`recipe.AdaptForXTransV`), and leaves out X-Trans IV recipes it can't adapt (D22).
- The fujitag fields record which variant matched (`Variant: X-Trans IV`); the description shows just the recipe name.

## Result

- **Exact**: the film simulation matches and the score is 0.
- **Partial** (shown as "Like …" in the title): the film simulation matches, the score is at most 2, and the best recipe is clearly ahead: the next best scores at least 1 point more. The description says what differs, e.g. `Differs: WB Auto 0R 0B (recipe Daylight +4R -5B)`.
- **No match**: tie, or too far off. The description starts with `Film Sim: Velvia` instead of a recipe; the settings are recorded all the same.
- Several exact matches (recipes with identical settings): all names, `Recipe: A / B (Classic Chrome)`.

So "recipe loaded, white balance switched for the scene, everything else identical" is still a partial match. The threshold and gap can be changed with `-threshold` and `-gap`, to tune them on real shots.

**Near miss.** When there is no match, the dry run also looks for the closest recipe with the film simulation ignored (score within the threshold) and notes it: `close to Fujicolor NPS 160 Pulled except: film simulation (recipe Classic Negative), FX Blue Weak (recipe Strong)`. This finds a C slot used with a changed film simulation. It is never written to the photo.

## Verification plan

1. Scrape report: the recipes in use must parse exactly as published.
2. One reference shot per recipe in use: each must come out as an exact match. Done on 45 X-T5 shots: all 8 recipes in use match exactly (19 shots), the two HDR shots with a recipe are partial matches (DR800), the rest have only a film simulation. This confirmed the encodings above.
3. Dry run over a real shooting day; review the CSV and tune the threshold.
4. Real run on a copy of one folder, checked in FastRawViewer, Finder and Apple Photos, then everything.
