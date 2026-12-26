# Pinball Fantasies Native

**English** | [Русский](README.ru.md)

Native, source-guided beta reimplementation of the DOS version of **Pinball Fantasies** for modern Windows, Linux, macOS and Android.

> **Important:** public builds include only the official 10-minute Party Land demo. To play the full game you need your own legally obtained DOS copy.

<p align="center">
  <img src="docs/screenshots/party-land.png" width="24%" alt="Party Land">
  <img src="docs/screenshots/speed-devils.png" width="24%" alt="Speed Devils">
  <img src="docs/screenshots/billion-dollar-gameshow.png" width="24%" alt="Billion Dollar Gameshow">
  <img src="docs/screenshots/stones-n-bones.png" width="24%" alt="Stones 'n Bones">
</p>

## Quick start

Download the latest [v0.2.0 release](https://github.com/voobrazimoe/pinball-fantasies-native/releases/tag/v0.2.0) for your platform:

- [Windows x86_64: PinballFantasies-Windows-x64.zip](https://github.com/voobrazimoe/pinball-fantasies-native/releases/download/v0.2.0/PinballFantasies-Windows-x64.zip) (or the single [pinballfantasies.exe](https://github.com/voobrazimoe/pinball-fantasies-native/releases/download/v0.2.0/pinballfantasies.exe))
- [Linux x86_64: PinballFantasies-x86_64.AppImage](https://github.com/voobrazimoe/pinball-fantasies-native/releases/download/v0.2.0/PinballFantasies-x86_64.AppImage)
- [macOS Apple Silicon ARM64: PinballFantasies-macOS-arm64.zip](https://github.com/voobrazimoe/pinball-fantasies-native/releases/download/v0.2.0/PinballFantasies-macOS-arm64.zip)
- [macOS Intel x86_64: PinballFantasies-macOS-x64.zip](https://github.com/voobrazimoe/pinball-fantasies-native/releases/download/v0.2.0/PinballFantasies-macOS-x64.zip)
- [Android ARM64 + x86_64: PinballFantasies-android.apk](https://github.com/voobrazimoe/pinball-fantasies-native/releases/download/v0.2.0/PinballFantasies-android.apk)
- [SHA256 checksums](https://github.com/voobrazimoe/pinball-fantasies-native/releases/download/v0.2.0/SHA256SUMS.txt)

> **Ball feels heavy?** So it does in the original DOS game: its default table angle is `HIGH`. Like the original, the port lets you set `ANGLE: LOW` in the F5 options (or on the launcher page), and the ball floats more.

## What's new in v0.2.0

- **Import from GOG.** Choose the GOG installer, a GOG installation, a CD image or a folder above the game. The installer does not have to be run.
- **Whole table with one key.** `V` switches between the whole table and the scrolling view.
- **Matrix above or below.** `MATRIX` in the F5 options moves the dot matrix, separately for the scrolling view and the whole table.
- **Shorter sound delay on Windows and Linux.** The sound queue no longer grows during play.
- **More robust.** On Windows the game keeps running when the sound device disappears, and a damaged high-score file no longer stops it from starting.

## Features

- All four tables: Party Land, Speed Devils, Billion Dollar Gameshow and Stones ’N Bones, with original rules, physics, music and high scores.
- Native builds for Windows, Linux, macOS and Android, no emulator.
- Bundled official 10-minute Party Land demo; import your own DOS copy for the full game.
- Gamepads (Xbox, PlayStation, Steam Deck), touch controls and shake to nudge on Android.
- CRT profiles (`LOTTES`, `HYLLIAN`, `PI`), remembered fullscreen, full-table view.
- Multiplayer for up to 8 players, as in the original.

See the [v0.2.0 release notes](https://github.com/voobrazimoe/pinball-fantasies-native/releases/tag/v0.2.0) and [gamepad / Steam Deck controls](docs/gamepads-steam-deck.md).

Every build starts by offering a choice until the full game is installed: **import the full game** from your original DOS folder, a GOG installation or the GOG installer itself, or **play the bundled 10-minute demo**. Imported files are validated and copied into the app's own storage; the choice no longer appears once the full game is imported.

For macOS 13 or later, download the ZIP for your Mac, extract it and launch the app. Choose **Import Full Game…** and select the game folder or the GOG installer; files are validated and copied into Application Support. Public Mac bundles are ad-hoc signed and not notarized. See [macOS build and usage](docs/macos.md) for details.

On Windows/Linux, **Import…** (Windows) or **Import game…** (Linux) copies the game from the chosen folder into `userdata/Data` beside the executable (Linux uses the desktop's `zenity` or `kdialog` folder chooser). You can also keep the original DOS data beside the executable, or point the port to it explicitly (`-data-dir` also takes a GOG installer or installation); both skip the choice:

```text
pinballfantasies.exe -data-dir "D:\Games\Pinball Fantasies"
```

```sh
chmod +x PinballFantasies-x86_64.AppImage
./PinballFantasies-x86_64.AppImage -data-dir "/path/to/Pinball Fantasies"
```

## Android quick start

Download the public `PinballFantasies-android.apk` from the v0.2.0 release above:

1. Install the APK and open Pinball Fantasies (Android 8.1 or later).
2. Tap **Import game folder** and choose the folder with the supported original DOS files listed below, a GOG installation or the GOG installer, or tap **Play 10-minute demo**.
3. The app validates and copies the 11 required PRG/MOD files and optional `PINBALL.CFG` into private app storage; the supplied originals remain unchanged.
4. Launch a table using the contextual touch controls, or attach a physical keyboard. Touch panels automatically hide while an external keyboard is active.

Apart from the 10-minute demo, no game files are bundled. The universal APK contains
arm64-v8a and x86_64, is development-signed, and supports 16 KB page-size devices. If an existing APK has a different signing key, uninstall it before installing this release, then reimport the game.
See [Android usage](docs/android.md) and [gamepad controls](docs/gamepads-steam-deck.md).

Four DOS installations are supported: the original retail release, the Power Pack
`21STCENT/FANTASY` set, and both Deluxe CD `PFD/FANTASY` sets (including the GOG
copy). Point the app at the folder holding the game files, at a folder above it, at
a CD image, or at a GOG installation or `setup_….exe` installer: the installer does
not have to be run. What counts is the game data, not the release or the installer's
version; the layout is detected automatically. See [runtime data](docs/runtime-data.md) for details.

Each supported installation provides these 11 required PRG/MOD runtime files:

```text
INTRO.PRG  INTRO.MOD  MOD2.MOD
TABLE1.PRG TABLE1.MOD
TABLE2.PRG TABLE2.MOD
TABLE3.PRG TABLE3.MOD
TABLE4.PRG TABLE4.MOD
```

The official **10-minute Party Land DOS demo** ships with every build. It runs
the demo's own intro, table selector (Party Land is the only playable table),
options and closing text; a game ends when the demo timer expires. A folder with
only the demo's `INTRO.PRG`, `INTRO.MOD`, `MOD2.MOD`, `TABLE1.PRG` and
`TABLE1.MOD` also works with `-data-dir`. See [the demo notes](docs/partyland-10min-demo.md) for what
is proved and what follows the full-game rules.

`PINBALL.CFG` is an optional legacy settings seed. Missing or malformed settings use native defaults; writable PFNC settings live in native state. Runtime accepts the supported consumed-data layout; exact whole-file hashes are reserved for research and parity fixtures.

The originals are treated as read-only data. Windows/Linux write native settings, high scores and logs to `userdata/` beside the executable/AppImage, with a per-user configuration directory as fallback. macOS imports originals into `~/Library/Application Support/PinballFantasies/Data/` and writes settings and high scores to `~/Library/Application Support/PinballFantasies/State/`, outside the app bundle.

Optional legacy `TABLE*.HI` files are read-only score seeds on every platform; the macOS and Android importers copy them with the full game. Without them the native factory scores are used.

## What is implemented

All four tables are playable:

- Party Land
- Speed Devils
- Billion Dollar Gameshow
- Stones ’N Bones

The port includes native table rules and state machines, integer ball physics, flippers, plunger, nudging and tilt, matrix display, lamps and animated playfield patches, high scores, options, tracker/module music and effects, resizable windows, platform fullscreen and native Windows/Linux/macOS platform backends. Windows uses Win32/GDI/waveOut, Linux uses SDL2, and macOS uses AppKit/Core Animation/AudioUnit around the shared Go engine and C ABI.

This is not DOSBox, an x86 interpreter or a wrapper around the original executable. The original files are decoded as data; their x86 code is never executed.

## Controls and multiplayer

Before loading a table:

| Key | Action |
|---|---|
| `F1`–`F4` | Select Party Land / Speed Devils / Billion Dollar Gameshow / Stones ’N Bones |
| `F5` | Options |

On macOS, where `F1`–`F8` control brightness and volume unless `Fn` is held, the digit keys `1`–`8` do the same as `F1`–`F8` everywhere in the game.

Inside a loaded table:

| Key | Action |
|---|---|
| `F1`–`F8` | Start a game with 1–8 players |
| `Enter` | Add a player before the first ball is launched |
| `Down Arrow` | Hold to charge the plunger, release to launch |
| Left/right `Shift`, `Ctrl`, `Alt` (`Option` on macOS) | Corresponding left/right flippers |
| `Space` | Nudge; repeated nudges can tilt |
| `P` | Pause |
| `M` | Cycle music modes |
| `S` | Cycle CRT profiles during play or pause |
| `V` | Whole table or scrolling view |
| `Alt+Enter` (Windows/Linux) | Toggle borderless fullscreen |
| `Option+Return`, `Command+F` or View → Toggle Full Screen (macOS) | Toggle native fullscreen |
| `Esc` | Back / quit according to the current screen |

On macOS, `Z` / `/` and Left / Right Arrow are alternate left/right flipper controls. If your Mac reports Shift sides reversed, enable **View → Swap Left/Right Shift**; the correction persists across launches and affects only Shift.

Gamepads are supported through SDL2 on Linux, XInput and native DualSense/DualShock 4 HID on Windows,
GameController on macOS and Android controller events: shoulders/triggers operate the flippers,
X charges/releases the plunger, Y nudges, and Start pauses. See
[gamepad controls and two Steam Deck layouts](docs/gamepads-steam-deck.md) for
menu controls, Steam Input setup and remaining physical-device checks.

Before the first launch, `F1`–`F8` can replace the player count and `Enter` can add a player up to eight. After the first launch the count is fixed for that game. Players rotate each ball round; extra balls stay with the player who earned them. Each player retains their own score and table state. The matrix presents the incoming player and ball immediately at handoff, before launch.

After an eight-player game, the original attract-mode behavior ignores `Enter`; use `F1`–`F8` to start the next game.

## RecompLauncher

Pinball Fantasies is listed on [RecompLauncher](https://recomplauncher.com/game/pinball-fantasies-native). From v0.1.10 every release also carries `PinballFantasies-Windows-x64.zip`, `PinballFantasies-Linux-x64.tar.xz` and the macOS zips with a `recomplauncher.json` on top, so the launcher installs and updates the game on Windows, Linux and macOS. In the launcher, pick your DOS game folder or skip it to play the bundled demo. Settings, high scores and imported files go to the launcher's own data folder (`RECOMPLAUNCHER_DATA`). There the options also live in a plain `settings.ini`, so balls, angle, music, scrolling, resolution, matrix, CRT and fullscreen can be changed on the game's page in the launcher; at start the game takes those values into its own `PINBALL.CFG` and `fullscreen.cfg`, and the F5 menu and the fullscreen key keep both in step (on macOS the fullscreen choice lives in settings.ini and the app's own preferences). Without the launcher only `PINBALL.CFG` is used, as before.

## Options and full-table mode

`ANGLE` works as in the DOS original. `HIGH` (the default, as in DOS without a saved `PINBALL.CFG`) is the steeper table: the ball falls faster and feels heavier. `LOW` subtracts the same three units of gravity as the original, so the ball floats more. Nudging (Space) moves the table exactly as far as in DOS.

The F5 settings offer `CRT: OFF`, `LOTTES`, `HYLLIAN` and `PI`. On Android, open **Options** to choose a profile or tap **CRT** in the in-game menu to cycle through them. The selection previews immediately and persists across launches. The profiles keep the frame's aspect ratio and soften scanlines when the window is too small to resolve them evenly.

CRT runs on the GPU everywhere: OpenGL on Windows and Linux, Metal on macOS, OpenGL ES on Android. Where none of them is available the game falls back to the plain presentation and hides the CRT option; a saved profile is kept for when the GPU path works again. To force the fallback, set `PF12_RENDERER=gdi` on Windows, `PF6_RENDERER=sdl` on Linux or `PF_MACOS_METAL=0` on macOS.

To keep input lag low, every platform reads input and draws just before the screen's next refresh instead of right after the previous one (Windows, macOS 14+, Linux with a vsynced OpenGL swap, Android 13+). `PF12_LATCH=off` (Windows, Linux) or `PF_MACOS_LATCH=off` (macOS) restores the previous timing. On a Mac with a ProMotion or Adaptive Sync screen, **View → Match Game Refresh Rate (71 Hz)** makes the screen run at the game's own rate in full screen, so fast scrolling is as even as on the original's 70 Hz VGA.

Lottes Fast uses a cosine beam and horizontal Gaussian filtering. Hyllian uses sharper cubic filtering and widens the beam on highlights. Pi Lite is a lightweight profile inspired by CRT-Pi. See [Lottes Fast](https://github.com/libretro/glsl-shaders/blob/master/crt/shaders/crt-lottes-fast.glsl), [CRT-Hyllian](https://github.com/libretro/glsl-shaders/blob/master/crt/shaders/hyllian/crt-hyllian.glsl) and [CRT-Pi](https://github.com/libretro/glsl-shaders/blob/master/crt/shaders/crt-pi.glsl).

Windows, Linux and macOS reopen in the last fullscreen or windowed mode. Use the same fullscreen shortcut to switch back to a window.

`SCROLLING: OFF` is a native extension that shows the complete 320×576 playfield together with the 320×33 matrix, producing a 320×609 logical frame. Gameplay continues through the same physics and rules as the scrolling modes. `V` switches to it and back at a table.

`MATRIX` puts the dot matrix above or below the table, and each view keeps its own place. By default the matrix is below the scrolling table, as in DOS, and above the whole table.

`ROTATE` turns the picture by 90 degrees for a monitor on its side while the desktop stays wide, on Windows, Linux and macOS. Turning it on shows the whole table, and turning it off gives the earlier view back. If the system itself shows the desktop upright, leave it off.

## Audio

The native mixer reproduces the original four-channel tracker/module playback and effects as 48 kHz signed 16-bit stereo. Tracker voices 0 and 3 are routed left, and 1 and 2 right, following the Amiga Paula channel layout.

## Build and verification

See [build instructions](docs/build.md). Public CI runs asset-free shared tests and native Windows/Linux checks, plus Apple SDK ARM64 host tests/build and an Intel x86_64 cross-build. It downloads no commercial game data or historical source. Hosted asset-free checks are separate from local original-backed validation. macOS original-backed replays and native journeys passed, and physical Mac gameplay/input acceptance is recorded in the [validation report](docs/macos-validation.md).

Useful project documentation:

- [macOS build and usage](docs/macos.md)
- [macOS validation](docs/macos-validation.md)
- [Architecture](docs/architecture.md)
- [Runtime data boundary](docs/runtime-data.md)
- [Provenance and licensing boundary](docs/provenance.md)

The preserved Party deterministic oracle is 1200 ticks, score `000002300000`, ball 2, frame SHA256 `f9b5160b3173c35f2798dd5e270e7ded40c33642605e21c0935cd083ff231a5e`.

## Beta limitations

On some Linux multi-monitor desktops, entering or leaving fullscreen may briefly flicker or move the window between displays.

## Local-only personal builder

For local Windows/Linux use, `./tools/build_personal_release.sh "/path/to/original/game"` creates self-contained builds under `release/personal/` from the same 11 game-data inputs and optional settings seed. These local builds contain your commercial game data and are **not distributable project releases**. Do not commit, push or upload them.

For macOS, `python3 tools/build_personal_macos.py "/path/to/original/game"` creates separate ARM64 and x86_64 apps with automatic first-run import. The same local-only commercial-data boundary applies.

## License and game data

Native code and project-authored material are released under the [MIT License](LICENSE), copyright (c) 2026 voobrazimoe.

Pinball Fantasies itself is not relicensed. Original commercial game data, artwork, music and historical/reference source material are not covered by the MIT license. This project claims no ownership of the original game's trademarks, artwork, music or commercial data.

See [provenance](docs/provenance.md) for the project boundary.
