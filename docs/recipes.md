# Recipes: format and vocabulary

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

- Other labels for the same setting: `Film Sim`, `Colour`, `Saturation`, `Highlights`, `Sharpening` (and the typo `Sharpeness`), `Noise Reduction`, `Tone Curve: -1H & +1S`, `D-Range Priority`, `Dynamic Range: DR-P Strong`, `Monochromatic Color: WC +2 & MG -1`. Text in brackets in a label is ignored: `Monochromatic Color (Toning)`.
- Unknown `Label: value` lines inside a recipe are recorded as unparsed (and shown in the report) instead of ending the recipe.
- Film simulation forms: `Provia/STD`, `Acros + R`, `Monochrome (Yellow Filter)` (= Monochrome+Ye), and `Acros (including +Ye, +R, or +G)` (Acros with any filter, as alternatives).
- Typographic minus signs and dashes (`−1`, `–1`).
- Alternatives: `Color Chrome FX Blue: Weak (or Off)` and `Shadow: +2 (or +1.5)` accept either value.
- Older multi-recipe pages, where each recipe has a heading and a bare film simulation line (`PRO Neg. Hi`) instead of `Film Simulation: ...`.
- Pages with several recipes are named after the heading above each recipe: the last short line that isn't a sentence, a photo caption (`Title – Place – Fujifilm X-T5`) or a credit. Same names get numbers.
- Sensor versions: a heading such as `Vibrant Arizona (X-Trans V)` / `(X-Trans IV)` / `(X-H1)` marks the version for that sensor. By default only the X-Trans V version is kept (`scrape -sensor`); the others are listed in the report.
- White balance: Auto, Auto White Priority, Auto Ambience Priority, Daylight, Shade, Fluorescent 1–3, Incandescent, Underwater, and Kelvin (`5900K`), with shifts written as `+4 Red & -5 Blue` or `R +2 B -4`. No shift means 0/0.

Lines it recognises but can't read end up in the recipe's `unparsed` list and in the scrape report.

## recipes.json

```json
{
  "generated": "2026-12-12T08:00:00Z",
  "listings": ["https://fujixweekly.com/fujifilm-x-trans-v-recipes/"],
  "recipes": [
    {
      "name": "Kodak Gold 200",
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
    }
  ]
}
```

Every setting is a list of accepted values; a missing setting isn't compared.

## Vocabulary

| Field | Values |
|---|---|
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
