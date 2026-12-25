# Recipes: format and vocabulary

For the films that recipes are named after, and when they were made, see [film-stocks.md](film-stocks.md).

## Contents

- [Contents](#contents)
- [How articles are read](#how-articles-are-read)
- [Sensors and variants](#sensors-and-variants)
- [recipes.json](#recipesjson)
- [Vocabulary](#vocabulary)
- [overrides.json (phase B)](#overridesjson-phase-b)

## How articles are read

Fuji X Weekly articles list a recipe as one setting per line:

```
Film Simulation: Classic Chrome
Grain Effect: Strong, Small
Color Chrome Effect: Weak
Color Chrome FX Blue: Off
White Balance: Daylight, +4 Red & -5 Blue
Dynamic Range: DR400
Highlight: -1.5
Shadow: +0.5
Color: +3
Sharpness: -2
High ISO NR: -4
Clarity: -2
ISO: Auto, up to ISO 6400
Exposure Compensation: +2/3 to +1 (typically)
```

The parser (`internal/recipe`) takes the article text, finds runs of these lines, and keeps a run as a recipe when it has a film simulation and at least five settings. That skips stray lines in the article text such as "Clarity: I set it to 0 when ...".

It also understands:

- Other labels for the same setting: `Film Sim`, `Colour`, `Saturation`, `Highlights`, `Sharpening` (and the typo `Sharpeness`), `Noise Reduction`, `Tone Curve: -1H & +1S`, `D-Range Priority`, `Dynamic Range: DR-P Strong`, `Monochromatic Color: WC +2 & MG -1`. Text in brackets in a label is ignored: `Monochromatic Color (Toning)`. Older articles: `Tone: +6 (warm)` and `B&W Toning: 0` are Monochromatic Color (warm/cool); `Highlight & Shadow: +3` sets both.
- `N/A` as a value means "not specified" (`Dynamic Range: N/A`).
- Unknown `Label: value` lines inside a recipe are recorded as unparsed (and shown in the report) instead of ending the recipe. Notes and settings that don't change the look (`Note:`, `Update:`, `Image Quality:`, `Aspect Ratio:`) are skipped silently.
- Film simulation forms: `Provia/STD`, `Acros + R`, `Monochrome (Yellow Filter)` (= Monochrome+Ye: one filter in brackets is that filter only), and a list of filters, `Acros (+Y, +R, +G)` or `Acros (including +Ye, +R, or +G)`: Acros without a filter or with any of them, as alternatives. Fuji X Weekly confirmed the list means "choose the one you want: no faux filter, +Y, +R, or +G" (Kodak Tri-X 400, 2020).
- Typographic minus signs and dashes (`−1`, `–1`).
- Alternatives: `Color Chrome FX Blue: Weak (or Off)` and `Shadow: +2 (or +1.5)` accept either value.
- Older multi-recipe pages, where each recipe has a heading and a bare film simulation line (`PRO Neg. Hi`) instead of `Film Simulation: ...`.
- Pages with several recipes are named after the heading above each recipe: the last short line that isn't a sentence, a photo caption (`Title – Place – Fujifilm X-T5`) or a credit.
  - Camera models, sensor names and filler are removed from headings and names: `Vintage Eterna for the Fujifilm X-H1, X-T3, & X-T30` → `Vintage Eterna`, `Pushed CineStill 800T (X100V + X-Pro3)` → `Pushed CineStill 800T`. The cameras give the variant's sensors.
  - A heading that is only a camera list (`X-Pro3, X100V, X-T4, X-S10, X-E4, & X-T30 II`) gives sensors; the heading above it gives the name.
  - Generic headings (`Exposure 1`, `Version 2`) aren't names.
  - Without usable headings, a title that lists exactly as many names as the page has recipes (`Expired Slide + Expired Slide v2`) names them in order. Otherwise the recipes are numbered (`Bleach Bypass #1`); numbered names are never merged with other articles.
- Sensor versions: a heading such as `Vibrant Arizona (X-Trans V)` / `(X-Trans IV)` / `(X-H1)` marks the version for that sensor.
- A setting given per sensor makes a variant per sensor, each with its own value and the recipe's other settings:
  - `Color Chrome FX Blue: Strong (X-Trans IV), Weak (X-Trans V)`, also with `;` or `or`. Camera models in the brackets give their sensor: `Color Chrome Effect: N/A (X-Trans III) or Off (X-T3/X-T30)`. Needs at least two bracketed values, with nothing after the last bracket, so `White Balance: Auto White Priority (X100V + X-Pro3: Auto), +4 Red & -7 Blue` (cameras of one sensor) is read as before.
  - `Color Chrome FX Blue: Strong — Weak for X-Trans V`: Weak for X-Trans V, Strong for the article's other sensors. Only for a sensor generation: `Off — N/A for X-T3/X-T30` (X-Trans IV models without FX Blue) is read as Off.
  - A sensor the article names but no such line does gets a variant with all the values as alternatives (or the value before the dash).
  - `fujitag parse` shows one entry per sensor for such a recipe.

## Sensors and variants

Fuji X Weekly often publishes one recipe in versions for different sensor generations: *Vibrant Arizona* for X-Trans V and IV differ only in FX Blue, and Kodachrome 64 has separate X-Trans IV and X-Trans V articles. Many people use the older version on a newer camera unchanged, so fujitag keeps every version as a **variant** of one recipe.

- **Sensors of a variant**: the sensor in its heading if there is one (`(X-Trans IV)`); otherwise every generation the article title or URL names (`X-Trans IV & X-Trans V`, `x-trans-iv-v`, `Fifth-Generation`, or a camera model such as `X100VI` → X-Trans V, `X-T4` → X-Trans IV), plus the generation of the listing pages the article is on. `GFX` only when no X-Trans generation is named. Empty when nothing says. A setting line with a value per sensor (`Color Chrome FX Blue: Strong (X-Trans IV), Weak (X-Trans V)`) splits the recipe into a variant per sensor (see How articles are read).
- **Same recipe**: the same name, ignoring case, curly quotes, dashes and extra spaces ("Reggie's Portra" = "Reggie’s Portra"; `recipe.NameKey`). Different names stay different recipes, including `v2`/`v3`.
- **Merging**: variants of the same recipe from any article or listing go into one recipe. Variants with identical settings become one variant with their sensors combined. The recipe takes the name of its newest-sensor variant, and variants are listed newest sensor first.
- The report lists every recipe with several variants, so a wrong merge (two different recipes with the same name) is easy to spot.
- White balance: Auto, Auto White Priority, Auto Ambience Priority, Daylight, Shade, Fluorescent 1–3, Incandescent, Underwater, and Kelvin (`5900K`), with shifts written as `+4 Red & -5 Blue` or `R +2 B -4`. No shift means 0/0.

Lines it recognises but can't read end up in the recipe's `unparsed` list and in the scrape report.

## recipes.json

```json
{
  "generated": "2026-12-12T08:00:00Z",
  "listings": [
    "https://fujixweekly.com/fujifilm-x-trans-v-recipes/",
    "https://fujixweekly.com/fujifilm-x-trans-iv-recipes/"
  ],
  "recipes": [
    {
      "name": "Kodak Gold 200",
      "variants": [
        {
          "sensors": ["X-Trans V"],
          "url": "https://fujixweekly.com/2023/10/24/kodak-gold-200-fujifilm-x-t5-x-trans-v-film-simulation-recipe/",
          "source": "listing",
          "film_simulation": ["Classic Chrome"],
          "dynamic_range": ["400"],
          "grain_roughness": ["Strong"],
          "grain_size": ["Small"],
          "color_chrome_effect": ["Weak"],
          "color_chrome_fx_blue": ["Off"],
          "white_balance": ["Daylight"],
          "wb_shift_red": [4],
          "wb_shift_blue": [-5],
          "highlight": [-1.5],
          "shadow": [0.5],
          "color": [3],
          "sharpness": [-2],
          "noise_reduction": [-4],
          "clarity": [-2],
          "iso": "Auto, up to ISO 6400",
          "exposure": "+2/3 to +1 (typically)"
        },
        {
          "sensors": ["X-Trans IV"],
          "url": "https://fujixweekly.com/...",
          "source": "listing",
          "film_simulation": ["Classic Chrome"],
          "...": "the X-Trans IV settings"
        }
      ]
    }
  ],
  "details": [
    {
      "url": "https://fujixweekly.com/2023/10/24/kodak-gold-200-fujifilm-x-t5-x-trans-v-film-simulation-recipe/",
      "name": "Kodak Gold 200",
      "author": "Ritchie Roesch",
      "description": "Warm, golden colours with a nostalgic feel, best in sunny daylight.",
      "tags": ["daylight", "warm", "vintage"]
    }
  ]
}
```

A recipe has one or more variants (see Sensors and variants above); each variant has its own full settings. Every setting is a list of accepted values; a missing setting isn't compared.

`details` holds what your AI agent added with `fujitag describe`; it is left out when there is nothing yet. `tags` are 1 to 4 words from a fixed list, most fitting first (see [usage.md](usage.md#fujitag-describe)); entries from before tags existed have none. An entry belongs to a recipe name in one article (`url` and `name`, compared like recipe names above), so versions for different sensors in the same article share it. Scraping builds `recipes` again but copies `details` as it is, including entries of recipes that aren't in the list at the moment. When a recipe is renamed (`extra-urls.txt`), its entry still applies if the article has one recipe and one entry.

## Vocabulary

| Field | Values |
|---|---|
| `sensors` | X-Trans V, X-Trans IV, X-Trans III, X-Trans II, X-Trans I, GFX |
| `film_simulation` | Provia, Velvia, Astia, Classic Chrome, Reala Ace, Pro Neg. Hi, Pro Neg. Std, Classic Negative, Nostalgic Neg., Eterna, Eterna Bleach Bypass, Acros, Acros+Ye, Acros+R, Acros+G, Monochrome, Monochrome+Ye, Monochrome+R, Monochrome+G, Sepia |
| `dynamic_range` | Auto, 100, 200, 400 |
| `d_range_priority` | Off, Auto, Weak, Strong |
| `grain_roughness` / `grain_size` | Off, Weak, Strong / Small, Large |
| `color_chrome_effect`, `color_chrome_fx_blue` | Off, Weak, Strong |
| `white_balance` | Auto, Auto White Priority, Auto Ambience Priority, Daylight, Shade, Fluorescent 1, Fluorescent 2, Fluorescent 3, Incandescent, Underwater, Kelvin |
| `kelvin` | e.g. 5900 (with Kelvin only) |
| `wb_shift_red`, `wb_shift_blue` | −9 … +9 |
| `highlight`, `shadow` | −2 … +4 in steps of 0.5 |
| `color`, `sharpness`, `noise_reduction` | −4 … +4 |
| `clarity` | −5 … +5 |
| `mono_warm_cool`, `mono_magenta_green` | −9 … +9 |

## overrides.json (phase B)

Hand-edited corrections applied on top of `recipes.json`, so a new scrape never loses them: X-T5 tweaks to older recipes (for example FX Blue Off instead of Weak), renames, extra recipes, and recipes to leave out.
