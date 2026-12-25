# Transferring recipes to a camera

Research for a possible separate tool that writes recipes to a Fujifilm camera's custom settings, and a survey of the tools and libraries that exist. It summarises a conversation with Claude. **Nothing here is part of fujitag**: today fujitag only exports recipes for pratik's Film Recipes app, which writes them to the camera (see [usage.md](usage.md#fujitag-recipes)). "Our tool" below is the possible new tool.

Status: 25 Dec 2026. Repository dates and features were checked on 24–25 Dec 2026 from code and documentation, not on a camera.

## Contents

- [Contents](#contents)
- [Goal](#goal)
- [Findings](#findings)
  - [How the transfer works](#how-the-transfer-works)
  - [Camera status](#camera-status)
  - [Other findings](#other-findings)
- [Conclusions](#conclusions)
  - [Language options for the four platforms](#language-options-for-the-four-platforms)
  - [Proposed next step](#proposed-next-step)
- [Open questions](#open-questions)
- [Tools and libraries](#tools-and-libraries)
  - [Camera connection](#camera-connection)
  - [Recipes and photos](#recipes-and-photos)
  - [Platform, cameras and licence](#platform-cameras-and-licence)
  - [Downloads](#downloads)
  - [Protocol documentation and formats](#protocol-documentation-and-formats)
  - [Bluetooth libraries for our own build](#bluetooth-libraries-for-our-own-build)
  - [Closed-source apps](#closed-source-apps)

## Goal

Load film simulation recipes from our own recipe database into the custom slots (C1–C7) of Fujifilm cameras.

**Requirements so far**

- A separate CLI tool first, not a browser tool. iPhone and Android apps later.
- Bluetooth as well as USB, because cables aren't always practical on the road.
- Minimum platforms: iPhone, Android, macOS and Windows.
- For the author first (X-T5), then released to a few others (one has an X-M5).
- Cameras: X-Processor 4, 5 and eventually 6, including the X-T4, X-T5, X-M5 and X-T6.

## Findings

### How the transfer works

There is no official public API that we found. Two unofficial methods are known:

| | USB | Bluetooth |
|---|---|---|
| Method | Writes each setting as a numbered PTP property | Downloads the whole settings file, changes one slot, fixes the checksum, sends everything back |
| Camera mode | USB RAW CONV./BACKUP RESTORE | Paired over Bluetooth |
| Main risk | Some values are refused or silently ignored | A restore replaces every camera setting |
| Model differences | Available settings vary by model | File layout varies by model |

Wi-Fi has no known route to the recipe slots.

**Key USB properties** (from the [FujiKit protocol spec](https://github.com/maam00/fujikit/blob/main/docs/FUJIFILM-PROTOCOL.md), documented on the X100VI)

| Code | Setting | Encoding |
|---|---|---|
| `D18C` | Slot selector | 1–7 |
| `D18D` | Slot name | Length-prefixed UTF-16LE |
| `D190` | Dynamic range | 100, 200, 400 |
| `D192` | Film simulation | 1–20 |
| `D195` | Grain | 1–5 |
| `D196` / `D197` | Color Chrome / FX Blue | 1 off, 2 weak, 3 strong |
| `D199` | White balance | For example `0x0002` Auto, `0x0004` Daylight |
| `D19A` / `D19B` | White balance shift red / blue | −9 to +9 |
| `D19C` | Kelvin | 2500–10000 |
| `D19D` / `D19E` | Highlight / Shadow | Value ×10 |
| `D19F` | Color | Value ×10 |
| `D1A0` | Sharpness | Value ×10 |

**Known traps**

- The camera can answer "OK" without saving a value, so always read back.
- Order matters, and some settings block others. Color is refused under Acros, for example.
- helios reports that the X-T5 refused Clarity over USB. Fuji X Weekly says Clarity needs the Still Image drive mode, which may explain it.
- pratik2358/fuji-recipes can't write DR Auto or Auto White Priority.
- On a Mac, the system process `ptpcamerad` can grab the camera first. Apple's ImageCaptureCore avoids this.
- On Windows, the built-in camera driver will probably block direct USB access. X RAW Studio uses Windows' own camera interface (WPD).

### Camera status

| Camera | Processor | USB | Bluetooth |
|---|---|---|---|
| X-T4 | 4 | Tested by FujiKit (firmware 2.12) | No open slot map found |
| X-T5 | 5 | Confirmed by several projects | Restore tested and documented (firmware 4.31) |
| X-M5 | 5 | Confirmed by an owner with Fuji Cookbook | No open slot map found |
| X-T6 | 6 | No open-source support found | No open-source support found |

- Target by processor, then check each model. The X-M5 pairs an X-Trans 4 sensor with X-Processor 5 and has only four slots (C1–C4).
- X-Processor 4 isn't uniform: the X-T3 and X-T30 don't offer the USB slot settings, and the X-Pro3 failed in tests.
- The closed-source app [FUJISTYLE](https://www.fujistyleapp.com/guides/supported-cameras/) lists USB and Bluetooth support for the X-T4, X-T5 and X-T6, so all three look feasible.
- The X-T6 adds a 21st film simulation, FORTE CHROME. We found no published code for it.

### Other findings

- **Chrome isn't enough:** browsers on iPhone run on Safari's engine, which has no Web Bluetooth.
- **X RAW Studio:** the Windows app is C++/CLI with separate camera libraries that appear to be C++ ([notes](https://github.com/ILFforever/fujifilm-ptp-recipes/blob/main/docs/reverse-engineering/xraw-studio-re-tracker.md)). Nothing found on the Mac version.
- **Warranty:** these tools are unofficial. Fuji X Weekly's author warns they may void the warranty ([article](https://fujixweekly.com/2026/08/20/new-send-recipes-to-your-camera-directly-from-the-fuji-x-weekly-app/)).
- **Privacy:** settings backups contain the camera's serial number and Wi-Fi password, so don't share them.

## Conclusions

1. **Build our own tool.** No open tool covers all four platforms, and none writes recipes over Bluetooth to the X-T5 as a finished feature.
2. **Recommended language: Kotlin Multiplatform.** It covers the CLI and all four platforms, and is close to Java. Bluetooth on Windows is the main risk. This is a recommendation, not yet a decision.
3. **Runner-up: Flutter,** especially if the CLI is dropped.
4. **Architecture:** a shared core that never touches hardware (recipe format, camera profiles, file patching, checksum, safety checks), a thin USB and Bluetooth layer per platform, then the CLI and apps. Keep camera profiles and test cases as data files.
5. **Order of work:** Bluetooth on all four platforms, then USB on Mac, then USB on Windows only if needed.
6. **Safety rules:** back up first, preview every change, read back after writing, and refuse untested models or firmware.

### Language options for the four platforms

| | Kotlin Multiplatform | Flutter | Swift | TypeScript + Capacitor |
|---|---|---|---|---|
| iPhone and Android apps | ✅ | ✅ | 🟡 separate Android screens | ✅ |
| Mac and Windows | ✅ | ✅ | 🟡 weak on Windows | 🟡 needs a desktop wrapper |
| Bluetooth on all four | 🟡 Windows is the risk | ✅ one plugin | 🟡 no shared route | 🟡 separate desktop solution |
| CLI | ✅ | 🟡 Bluetooth plugin needs a Flutter app | ✅ Mac | ✅ |

Also considered:

- **Go:** fastest route to a CLI, but both apps still need their own interface and connection code.
- **Rust:** strong shared core, but a new language plus Swift and Kotlin for the apps.
- **Python:** good for experiments, poor for phone apps.
- **Java:** no practical iPhone route.
- **Web only:** ruled out by the iPhone.

### Proposed next step

A small read-only Kotlin program that pairs with the X-T5 and downloads its settings over Bluetooth, tested on a Mac and a Windows PC. If Windows fails, switch to Flutter.

## Open questions

1. Is a CLI still a must-have, or could we go straight to an app?
2. Is there a Windows PC with Bluetooth to test on?
3. Are the feature phases right, or should something move into phase 1?
4. Who has an X-T4 or X-T6 we could test with?
5. Does Clarity work over USB on the X-T5 in Still Image drive mode?
6. Do the X-T4 and X-M5 settings files resemble the X-T5's? We'd need to map them.
7. May we redistribute the recipes in our database when we release the tool?

## Tools and libraries

**Legend:** ✅ yes, 🟡 partial, experimental or limited to certain models, – not found. Numbers in our row are suggested phases.

### Camera connection

"Slots" are C1–C7. "All settings" means the camera's whole settings file.

| Tool | Read slots (USB) | Write slots (USB) | Check after writing | Back up all settings (USB) | Restore all settings (USB) | Bluetooth pairing | Back up all settings (Bluetooth) | Write recipe (Bluetooth) |
|---|---|---|---|---|---|---|---|---|
| **Our tool (target)** | **1** | **1** | **1** | **1** | **1** | **1** | **1** | **1** |
| [FujiKit](https://github.com/maam00/fujikit) | ✅ | ✅ | ✅ | ✅ | 🟡 | ✅ | ✅ | 🟡 |
| [helios](https://github.com/KyleOndy/dotfiles/tree/main/nix/pkgs/helios) | ✅ | ✅ | ✅ | ✅ | ✅ | – | – | – |
| [fujistuff](https://pypi.org/project/fujistuff/) | 🟡 | 🟡 | ✅ | 🟡 | 🟡 | 🟡 | 🟡 | 🟡 |
| [vekaev/fuji-recipes](https://github.com/vekaev/fuji-recipes) | ✅ | 🟡 | ✅ | ✅ | 🟡 | – | – | – |
| [grawji](https://github.com/p5k369/grawji) | ✅ | 🟡 | ✅ | 🟡 | 🟡 | – | – | – |
| [FilmKit](https://github.com/eggricesoy/filmkit) | ✅ | ✅ | ✅ | – | – | – | – | – |
| [pratik2358/fuji-recipes](https://github.com/pratik2358/fuji-recipes) | ✅ | ✅ | ✅ | – | – | – | – | – |
| [filmsimulation-studio](https://github.com/StephanHerbe/filmsimulation-studio) | ✅ | ✅ | ✅ | – | – | – | – | – |
| [fufulens](https://github.com/noeltan/fufulens) | ✅ | ✅ | ✅ | – | – | – | – | – |
| [Fuji Cookbook](https://github.com/zgrimz/fuji-cookbook) | ✅ | ✅ | ✅ | – | – | – | – | – |
| [fuji-recipes-app](https://github.com/justbondarenko/fuji-recipes-app) | ✅ | ✅ | ✅ | – | – | 🟡 | 🟡 | 🟡 |
| [FujiSync](https://github.com/ILFforever/FujiSync) | ✅ | ✅ | 🟡 | – | – | – | – | – |
| [Kata](https://github.com/parth181195/kata) | ✅ | ✅ | ✅ | – | – | – | – | – |
| [Filmcase](https://github.com/gosku/Filmcase) | ✅ | ✅ | ✅ | 🟡 | 🟡 | – | – | – |
| [libfuji](https://github.com/petabyt/libfuji) | – | – | – | ✅ | 🟡 | ✅ | ✅ | – |
| [fuji-bridge](https://github.com/Th0rgal/fuji-bridge) | – | – | – | – | – | ✅ | ✅ | – |
| [fffw](https://github.com/tiredboffin/fffw) | – | – | – | – | – | 🟡 | 🟡 | – |
| [furble](https://github.com/gkoh/furble) | – | – | – | – | – | ✅ | – | – |
| [libgphoto2](https://github.com/gphoto/libgphoto2) | – | – | – | – | – | – | – | – |
| [rawji](https://github.com/pinpox/rawji) | – | – | – | – | – | – | – | – |

### Recipes and photos

| Tool | Recipe library | Recipe from pasted text | Recipe from a photo | Share a recipe | Preview on a RAW file | Photo import |
|---|---|---|---|---|---|---|
| **Our tool (target)** | **1** | **2** | **2** | **2** | **3** | **Not planned** |
| [FujiKit](https://github.com/maam00/fujikit) | 🟡 | – | 🟡 | 🟡 | ✅ | ✅ |
| [helios](https://github.com/KyleOndy/dotfiles/tree/main/nix/pkgs/helios) | 🟡 | ✅ | – | 🟡 | – | ✅ |
| [fujistuff](https://pypi.org/project/fujistuff/) | 🟡 | – | – | 🟡 | – | – |
| [vekaev/fuji-recipes](https://github.com/vekaev/fuji-recipes) | ✅ | 🟡 | ✅ | 🟡 | ✅ | – |
| [grawji](https://github.com/p5k369/grawji) | ✅ | ✅ | ✅ | ✅ | ✅ | – |
| [FilmKit](https://github.com/eggricesoy/filmkit) | ✅ | ✅ | 🟡 | ✅ | ✅ | – |
| [pratik2358/fuji-recipes](https://github.com/pratik2358/fuji-recipes) | ✅ | ✅ | – | ✅ | 🟡 | – |
| [filmsimulation-studio](https://github.com/StephanHerbe/filmsimulation-studio) | ✅ | – | – | 🟡 | – | – |
| [fufulens](https://github.com/noeltan/fufulens) | ✅ | ✅ | ✅ | 🟡 | – | – |
| [Fuji Cookbook](https://github.com/zgrimz/fuji-cookbook) | ✅ | ✅ | ✅ | ✅ | ✅ | – |
| [fuji-recipes-app](https://github.com/justbondarenko/fuji-recipes-app) | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| [FujiSync](https://github.com/ILFforever/FujiSync) | ✅ | 🟡 | ✅ | ✅ | – | 🟡 |
| [Kata](https://github.com/parth181195/kata) | ✅ | 🟡 | – | ✅ | – | – |
| [Filmcase](https://github.com/gosku/Filmcase) | ✅ | 🟡 | ✅ | ✅ | – | – |
| [libfuji](https://github.com/petabyt/libfuji) | – | – | – | – | ✅ | ✅ |
| [fuji-bridge](https://github.com/Th0rgal/fuji-bridge) | – | – | ✅ | – | – | ✅ |
| [fffw](https://github.com/tiredboffin/fffw) | – | – | – | – | – | – |
| [furble](https://github.com/gkoh/furble) | – | – | – | – | – | – |
| [libgphoto2](https://github.com/gphoto/libgphoto2) | – | – | – | – | – | ✅ |
| [rawji](https://github.com/pinpox/rawji) | – | – | – | – | ✅ | – |

### Platform, cameras and licence

| Tool | Language | Runs on | Recipe writing tested on | Last commit | Licence |
|---|---|---|---|---|---|
| [FujiKit](https://github.com/maam00/fujikit) | Swift | Mac CLI, iPhone library | X-T4, X-T50, X-T30 III, X-E5, X100V, X100VI | 24 Dec 2026 | MIT |
| [helios](https://github.com/KyleOndy/dotfiles/tree/main/nix/pkgs/helios) | Python | Linux | X-T5 | 7 Oct 2026 | MIT |
| [fujistuff](https://pypi.org/project/fujistuff/) | Python | Mac | X-T3 | 4 Dec 2026 (release) | MIT |
| [vekaev/fuji-recipes](https://github.com/vekaev/fuji-recipes) | Swift | Mac, iPhone, iPad | Simulator only | 29 Nov 2026 | MIT |
| [grawji](https://github.com/p5k369/grawji) | Python | Linux | Experimental, varies by model | 22 Dec 2026 | GPL |
| [FilmKit](https://github.com/eggricesoy/filmkit) | TypeScript | Chrome-type browsers | X100VI | 26 Mar 2026 | MIT |
| [pratik2358/fuji-recipes](https://github.com/pratik2358/fuji-recipes) | JavaScript | Chrome, Edge | X100VI (FilmKit's tests) | 12 Dec 2026 | None found |
| [filmsimulation-studio](https://github.com/StephanHerbe/filmsimulation-studio) | JavaScript, Swift | Mac with Chrome | X-T5 | 13 Dec 2026 | None found |
| [fufulens](https://github.com/noeltan/fufulens) | TypeScript | Chrome, Edge | X100VI (FilmKit's tests) | 23 Sep 2026 | None found |
| [Fuji Cookbook](https://github.com/zgrimz/fuji-cookbook) | Swift | iPhone, iPad | X-M5, X-T50, GFX100S | 16 Nov 2026 | Apache 2.0 |
| [fuji-recipes-app](https://github.com/justbondarenko/fuji-recipes-app) | Kotlin | Android | X-T50 | 21 Nov 2026 | MIT |
| [FujiSync](https://github.com/ILFforever/FujiSync) | Kotlin | Android | X-T5, X-H2 | 21 Dec 2026 | MIT |
| [Kata](https://github.com/parth181195/kata) | Dart (Flutter) | Android, Linux | X-S20 | 24 Aug 2026 | MIT |
| [Filmcase](https://github.com/gosku/Filmcase) | Python | Local web server | X-S10, X-T2 | 24 Dec 2026 | GPL |
| [libfuji](https://github.com/petabyt/libfuji) | C | Library | – | 22 Dec 2026 | MIT |
| [fuji-bridge](https://github.com/Th0rgal/fuji-bridge) | Rust, Kotlin, Lean | Linux, Android | – | 21 Dec 2026 | MIT |
| [fffw](https://github.com/tiredboffin/fffw) | Python, C | Research tools | – | 19 Oct 2026 | MIT-style |
| [furble](https://github.com/gkoh/furble) | C++ | ESP32 remote | – | 14 Sep 2026 | MIT |
| [libgphoto2](https://github.com/gphoto/libgphoto2) | C | Library | – | 21 Dec 2026 | LGPL |
| [rawji](https://github.com/pinpox/rawji) | Python | Linux, Mac | – | 6 Dec 2026 | GPL |

### Downloads

| Tool | Get it |
|---|---|
| filmsimulation-studio | [Clone the repository](https://github.com/StephanHerbe/filmsimulation-studio) and run its build script (Mac) |
| fuji-recipes-app | [APK releases](https://github.com/justbondarenko/fuji-recipes-app/releases) (Android) |
| Fuji Cookbook | [App Store](https://apps.apple.com/app/id6809646545) (iPhone, iPad) |
| FujiSync | [APK releases](https://github.com/ILFforever/FujiSync/releases) (Android) |
| FilmKit | [filmkit.eggrice.soy](https://filmkit.eggrice.soy) (Chrome on a computer or Android) |
| vekaev/fuji-recipes | [DMG download](https://github.com/vekaev/fuji-recipes/releases/latest/download/FujiRecipes-mac.dmg) (Mac) |

### Protocol documentation and formats

| Source | What it covers | Last commit | Licence |
|---|---|---|---|
| [fujifilm-camera-protocol-data](https://github.com/mjanssen/fujifilm-camera-protocol-data) | X-T5 slot map, checksum and tested Bluetooth restore | 16 Nov 2026 | CC BY |
| [fujifilm-ptp-recipes](https://github.com/ILFforever/fujifilm-ptp-recipes) | USB recipe protocol (X-T5 confirmed) and X RAW Studio research | 13 Dec 2026 | Mixed, docs are Creative Commons |
| [FujiKit protocol spec](https://github.com/maam00/fujikit/blob/main/docs/FUJIFILM-PROTOCOL.md) | USB, Bluetooth and settings file, with an evidence level for each fact | See FujiKit | MIT |
| [open-fuji-recipe](https://github.com/gosku/open-fuji-recipe) | Open JSON format for sharing recipes, used by Filmcase and Kata | Not recorded | Not recorded |

### Bluetooth libraries for our own build

| Library | For | Platforms | Note |
|---|---|---|---|
| [Blue Falcon](https://github.com/Reedyuk/blue-falcon) | Kotlin | iPhone, Android, Mac, Windows, Raspberry Pi, JavaScript | Lists Windows as stable |
| [Kable](https://github.com/JuulLabs/kable) | Kotlin | iPhone, Android, Mac, JavaScript, desktop Java | Desktop Java support was introduced as experimental |
| [universal_ble](https://pub.dev/packages/universal_ble) | Flutter | iPhone, Android, Mac, Windows, Linux, web | One plugin, includes pairing |
| [btleplug](https://docs.rs/crate/btleplug/0.12.0) | Rust | Cross-platform | Used by Kable's desktop support |

### Closed-source apps

| App | Relevance |
|---|---|
| [FUJISTYLE](https://www.fujistyleapp.com/guides/supported-cameras/) | Lists USB and Bluetooth for the X-T4, X-T5 and X-T6, on iPhone and Android |
| [Fuji X Weekly](https://fujixweekly.com/2026/08/20/new-send-recipes-to-your-camera-directly-from-the-fuji-x-weekly-app/) | Sends recipes to the camera from the app. Its author calls the feature experimental |
| [FUJIFILM X RAW STUDIO](https://www.fujifilm-x.com/global/support/download/software/x-raw-studio/) | Official app that can copy profiles to and from custom settings over USB |
