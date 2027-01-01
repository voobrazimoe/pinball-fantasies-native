# trilogy

The parts of the Pinball Fantasies port that do not depend on the game,
shared with the ports of the other games of the trilogy. Each game
provides its own logic; everything around it lives here.

- `hostabi`: the C ABI between the native hosts (`hosts/`) and a game
  engine (`abi.h`), and the Go side of it. A game's engine package calls
  `hostabi.Register` with a function that loads its `Core`, and builds
  with `-buildmode=c-archive` or `c-shared`.
- `media`: verified sample banks from DOS modules, Dreams ADF disks and the Fantasies CD32 data track. See [local checks](media/README.md).
- `modplayer`: the ProTracker module player and sample effects.
- `hosts/macos`: the AppKit/Metal host. A game supplies `hosts/macos/game.h`
  (name, frame rate, window and logical size, the Tab key).
- `hosts/android`: the Android host, Java and C++. A game's app adds
  `java` to its sources and builds `cpp` with `PF_ENGINE_DIR` and `PF_LOG_TAG`.
  It supplies, in the same Java package, a `HostActivity` with its `Game`
  (names, selector cards, colors) and `GameData` (import), and its own
  Activity, manifest, icon and signing. `pf_engine_pointer` and `pf_import`
  serve games with a pointer menu or an import written in Go; `PickedData` is
  the `GameData` for the latter. `PF_GAME_DIR` names the folder with `game.h`
  for frames without square pixels.
- `desktop`: the Linux (SDL2) and Windows (Win32) host as a Go package.
  `desktop.Run` shows a `hostabi.Core` in one window with the GPU CRT
  presenter, PCM output, keyboard, mouse plunger and gamepads; a game sets
  `desktop.Title` and passes its fullscreen preference callbacks.
- `gamepad`: polled controller state (XInput, Sony HID reports) as the
  standard button events of `hostabi` gamepad input.
- `crt`: the CRT profiles as one GLSL fragment shader.
- `diagnostics`: optional host chatter, enabled by `PF_DIAGNOSTICS=1`.
- `storage`: where a game writes: `userdata` beside the executable
  (portable), else the user's configuration folder, under RecompLauncher
  `RECOMPLAUNCHER_DATA`; never the original game folder.
- `launch`: the first start without game files (Linux and Windows): a
  dialog to import the original game (validated, copied into storage), play
  a bundled demo when there is one, or quit.
- `original`: finds a game's original files in a folder, a CD image, a GOG
  installation or a GOG installer (Inno Setup), which it unpacks itself. `Scanner` passes all the folders of a choice,
  for a program that looks for more than one game.
- `settings`: `fullscreen.cfg`, the launcher's `settings.ini` (key=value,
  each game maps its options onto keys) and atomic file writes.
- `overlay`: a short notice over the frame in a small built-in font, such
  as the CRT profile's name when S changes it.
- `music`: the M key's three modes (music and jingles, jingles only,
  effects only) and their `settings.ini` values.
- `headphones`: softer stereo for headphones: each side gets the lows of the
  other. Off, it leaves the sound alone.
- `cdaudio`: a game CD's audio tracks from OGG files (GOG's
  `MUSIC/TrackNN.ogg`), for games that ask MSCDEX to play CD audio.

This is a separate Go module so that other repositories can import it:

    go get github.com/voobrazimoe/pinball-fantasies-native/trilogy@<commit>

It must not import anything of the Fantasies port.
