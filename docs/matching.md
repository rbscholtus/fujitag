# Matching a photo to a recipe

How fujitag decides which recipe a photo was taken with (phase B; not built yet). The settings come from the Fujifilm MakerNote, read with ExifTool; the recipes from `recipes.json` plus `overrides.json`.

## Settings compared

| Setting | ExifTool tag (`-n`) | Kind | Notes |
|---|---|---|---|
| Film simulation | `FilmMode`, `Saturation` | must match | B&W sims (Acros, Monochrome, Sepia, with filters) are stored in `Saturation`; `FilmMode` is then empty |
| White balance mode | `WhiteBalance` | category | Kelvin: also compare `ColorTemperature` |
| WB shift red, blue | `WhiteBalanceFineTune` | steps | Stored ×20 (camera R+2 is `40`). Only compared when the WB mode matches: Fuji keeps a separate shift per WB mode |
| Highlight, shadow | `HighlightTone`, `ShadowTone` | steps of 0.5 | Stored inverted and ×16 (−64 = +4); to be confirmed on X-T5 files |
| Color | `Saturation` | steps | Same tag as the B&W sims |
| Sharpness | `Sharpness` | steps | Non-linear codes (0x82 = −1, 0x84 = +1) |
| Noise reduction | `NoiseReduction` (0x100e) | low weight | Nearly every recipe uses −4 |
| Clarity | `Clarity` | steps | Stored ×1000 |
| Grain | `GrainEffectRoughness`, `GrainEffectSize` | category | Off / Weak / Strong; Small / Large |
| Color Chrome Effect, FX Blue | `ColorChromeEffect`, `ColorChromeFXBlue` | category | Off / Weak / Strong |
| Dynamic range | `DynamicRangeSetting`, `DevelopmentDynamicRange` | category | With DR-Auto the actual DR changes per shot, so only "Auto" is compared. A fixed DR is ignored when the ISO was too low for it |
| D-Range Priority | `DRangePriority*` | category | |
| Monochromatic colour | `BWAdjustment`, `BWMagentaGreen` | steps | B&W recipes only |
| ISO, exposure compensation | | ignored | They change per shot |

A setting the recipe doesn't specify is not compared. A recipe that lists alternatives ("FX Blue Weak or Off") accepts any of them.

## Score

The score is the sum of the differences between the photo and a recipe:

- Numeric settings: 1 point per step. Highlight and shadow: 1 point per half step. Example: Clarity 0 vs −2 = 2 points.
- Category mismatch (grain, Color Chrome, FX Blue, DR, D-Range Priority): 1 point.
- White balance mode: a flat 2 points, and the WB shift is then not compared, because switching WB mode in the field also swaps in that mode's shift. Switching between Auto, Auto White Priority and Auto Ambience Priority costs 1 point.
- Noise reduction: 0.5 points.

## Variants and sensors

A recipe can have several variants, one per sensor generation it was published for (see [recipes.md](recipes.md)). The photo's camera model, read from its metadata, gives its sensor generation.

- A recipe's score is the score of its **best-matching variant**. Variants of one recipe never compete with each other: the "clearly ahead" rule below only compares different recipes.
- Ties between recipes: prefer the recipe whose best variant is for the photo's sensor.
- A variant that doesn't specify a setting the photo's camera has (an X-Trans III recipe has no FX Blue, grain size or Clarity) can give at most a partial match, never an exact one. Otherwise sparse old recipes would "exactly" match many photos.
- Sensors are not a filter: an X-Trans IV recipe used unchanged on an X-T5 still matches.
- The fujitag fields record which variant matched (`Variant: X-Trans IV`); the description shows just the recipe name.

## Result

- **Exact**: the film simulation matches and the score is 0.
- **Partial (≈)**: the film simulation matches, the score is at most 2, and the best recipe is clearly ahead: the next best scores at least 1 point more. The description line says what differs, e.g. `Recipe: ≈ Kodak Gold 200 (Classic Chrome), differs: WB Auto (recipe Daylight +4R/−5B)`.
- **No match**: tie, or too far off. The description line is just `Film Simulation: Velvia`; the fujitag `Settings` field still records the settings.
- Several exact matches (recipes with identical settings): all names, `Recipe: A / B (Classic Chrome)`.

The threshold and weights live in a config file, so they can be tuned on real shots without a new release. So "recipe loaded, white balance switched for the scene, everything else identical" is still a partial match.

## Verification plan

1. Scrape report: the recipes in use must parse exactly as published.
2. One reference shot per recipe in use: each must come out as an exact match. This also confirms how ExifTool encodes WB mode, WB shift and half-step tones on the X-T5.
3. Dry run over a real shooting day; review the CSV and tune the threshold.
4. Real run on a copy of one folder, checked in FastRawViewer, Finder and Apple Photos, then everything.
