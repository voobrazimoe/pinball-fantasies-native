# PF application icon

`pf-icon-master.png` is the source of every icon: a 1024 px tile with a steel P,
an amber F, a trail and a ball, on a transparent ground. The picture was supplied
by the project owner; the tile is cut out of its dark background.

## Regeneration

Requires the repository Go toolchain, Python 3 and Pillow:

```sh
python3 tools/export_app_icons.py
python3 tools/check_app_icons.py
```

`tools/export_app_icons.py --cut PICTURE` first makes the master from the
original 2048 px picture, which is not in the repository. The exporter also runs
`github.com/akavel/rsrc@v0.10.2` to create
`internal/platform/pficon_windows_amd64.syso`. Exports are checked in, so normal
builds need neither Pillow nor the resource compiler.

## Platform exports

- Android: an adaptive icon whose background carries the tile's shading out to
  the edge of the mask, a white monochrome layer for themed icons (API 33+), and
  plain and round tiles, in five densities. The drawing lies inside the 66/108
  safe circle, so no mask clips it.
- Windows: the ICO holds 16/24/32/48/64/128/256 px. Go links the AMD64 `.syso`
  automatically; Win32 loads group icon #1 for the window and the taskbar. Check
  a linked program with `python3 tools/check_app_icons.py --exe bin/pinballfantasies.exe`.
- macOS: the ICNS holds sizes through 1024 px with the usual margin around the
  tile. The build copies it into `Contents/Resources/pf-icon.icns`.
- Linux: `png/SIZE/pinballfantasies.png` in the hicolor folders, at the root of
  the AppDir and as `.DirIcon`.
