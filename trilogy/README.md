# trilogy

The parts of the Pinball Fantasies port that do not depend on the game,
shared with the ports of the other games of the trilogy. Each game
provides its own logic; everything around it lives here.

- `hostabi`: the C ABI between the native hosts (`hosts/`) and a game
  engine (`abi.h`), and the Go side of it. A game's engine package calls
  `hostabi.Register` with a function that loads its `Core`, and builds
  with `-buildmode=c-archive` or `c-shared`.
- `modplayer`: the ProTracker module player and sample effects.
- `hosts/macos`: the AppKit/Metal host. A game supplies `hosts/macos/game.h`
  (name, frame rate, window and logical size, the Tab key).
- `desktop`: the Linux (SDL2) and Windows (Win32) host as a Go package.
  `desktop.Run` shows a `hostabi.Core` in one window with the GPU CRT
  presenter, PCM output, keyboard, mouse plunger and gamepads; a game sets
  `desktop.Title` and passes its fullscreen preference callbacks.
- `gamepad`: polled controller state (XInput, Sony HID reports) as the
  standard button events of `hostabi` gamepad input.
- `crt`: the CRT profiles as one GLSL fragment shader.
- `diagnostics`: optional host chatter, enabled by `PF_DIAGNOSTICS=1`.

This is a separate Go module so that other repositories can import it:

    go get github.com/voobrazimoe/pinball-fantasies-native/trilogy@<commit>

It must not import anything of the Fantasies port.
