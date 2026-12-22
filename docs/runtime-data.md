# Runtime data boundary

The full native port requires data from a supported DOS installation of Pinball Fantasies. Public source and public release binaries contain none of that data; they carry only the official 10-minute Party Land demo (`internal/demodata/assets/demo`: its five runtime files plus the 2 KB `PINBALL.EXE` launcher, read only for its closing text and never executed). Until a full game is imported, every host offers importing it or playing that demo.

## Required files

```text
INTRO.PRG
INTRO.MOD
MOD2.MOD
TABLE1.PRG
TABLE1.MOD
TABLE2.PRG
TABLE2.MOD
TABLE3.PRG
TABLE3.MOD
TABLE4.PRG
TABLE4.MOD
```

These eleven PRG/MOD files are read-only game data. Names are matched without regard to letter case, as on DOS, so copies such as `intro.prg` also load; two files whose names differ only in case are rejected as ambiguous. The shared decoders validate the supported consumed-data layout, not exact whole-file identity. Windows, Linux and the macOS importer/host all use `frontend.LoadConfigured`. See [the compatibility audit](runtime-compatibility-audit.md) for the file-by-file policy and extension rules.

`PINBALL.CFG` is optional mutable settings, separate from commercial payload. A valid six-byte DOS record may seed native settings. Missing or malformed CFG uses native defaults. Native state may contain a valid versioned PFNC record. No CFG hash is required.

## What is decoded

PRG files provide playfield graphics and structured records used by the native implementation, including matrix text and presentation records, lamp/animation data, physics/table records and other table-specific data. MOD files provide the original tracker/module music and samples.

The program never executes original x86 code. Source addresses and record maps identify data to decode; native Go code implements the gameplay behavior.

## Writable state

Native writable data is kept separately from the original installation. Windows/Linux use:

```text
userdata/
```

This includes settings, high scores and logs. If the directory beside the executable/AppImage is not writable, the normal per-user configuration directory is used as fallback. The Windows/Linux CLI provides `-config-dir` and `-high-score-dir` overrides.

macOS imports originals into `~/Library/Application Support/PinballFantasies/Data/` and writes native settings/high scores in the sibling `State/` directory. It does not write `userdata/` beside the app or modify the bundle. The native importer copies the PRG/MOD files, optional CFG and, for the full game, optional legacy `TABLE*.HI` score seeds. See [macOS storage and import](macos.md).

Optional legacy `TABLE*.HI` files may be read as score seeds in a normal asset-free installation; the macOS and Android importers copy them into the imported data. They are never required runtime inputs and are not modified. Without them, the native factory high-score tables are used.

## Personal builds

The local-only personal builder embeds the eleven compatible game-data files above and an optional CFG settings seed into the resulting EXE/AppImage or macOS app. Personal macOS bundles automatically import their Resources/Data contents into Application Support on first launch, preserving an existing valid import and native state. Those artifacts therefore contain the user's commercial game data and must not be distributed as project releases. Public GitHub release binaries carry no data beyond the bundled demo.

## Fonts and presentation

Game matrix fonts and presentation records come from the supplied game data where applicable. The small native sidebar font used by the frontend is project-authored code rather than a redistributed PC BIOS or emulator ROM font.

See [provenance](provenance.md) for the licensing boundary.

Every import accepts the folder with these files, a folder above it, a CD image (ISO or raw), a GOG installation (its `game.gog` is such an image) and a GOG installer, which is read directly and never run (`trilogy/original`). Neither the release nor the installer's version is checked: the game files found inside are validated like any others.

Supported linked DOS layouts are A (`dos-retail-linked-v1`), Power Pack-marked B (`dos-powerpack-linked-v1`), Deluxe CD-family C (`dos-deluxe-cd-alt-linked-v1`), and the proved Deluxe CD/GOG runtime file-set D (`dos-deluxe-cd-linked-v1`). Each installation must match one coherent profile across all five PRGs. All use the same import UI and engine. B/C/D preserve S_EMPTY priority 0; A retains priority 1. C/D share TABLE relocation metadata, actual 320×123/320×117 startup geometry and typed Stones handler translation. C has separate INTRO source addresses and factory initials. Only A is the pinned canonical oracle. The official 10-minute Party Land demo is a separate five-file profile; see [the demo notes](partyland-10min-demo.md). Other demos and unidentified layouts remain unsupported. No Rev1/Rev2, Gold Pack or Deluxe chronology is asserted. See [C validation](runtime-layout-c-validation.md) and [D validation](runtime-layout-d-validation.md).
