# Browser version

`cmd/pfweb` is the shared engine compiled to WebAssembly, and `hosts/web` is the
page around it, made for Safari on an iPhone. On an iPhone XS and a newer one
the owner measured a steady 60 frames a second, with 2 to 5 ms per frame for the
engine (2026-12-25).

```sh
sh tools/build_web.sh          # writes bin/web
python3 -m http.server -d bin/web 8000
```

Any static host will do, but outside `localhost` it has to use HTTPS:
AudioWorklet needs it.

- `files.js` gives Go's `os` package a file system in memory, and keeps
  `/data` and `/state` in IndexedDB. The engine reads and writes ordinary files,
  so import, settings, scores and the suspended game are the same code as in the
  apps.
- `host.js` advances the engine once per displayed frame, draws the frame, and
  holds the touch zones and panels in the Android app's proportions.
- `screen.js` presents frames with WebGL, nearest or through the shared CRT
  shader (`trilogy/crt/shader.glsl`). WebGL 2 runs that shader in two
  passes, about a third of the work. An older phone (iPhone
  XS) still leaves pictures out with it, at 60% of the resolution and with a
  one-read shader too, so the page turns CRT off where pictures come late. A
  player who turns it on again keeps it. Without WebGL
  there is a plain canvas and the CRT option is hidden.
- `pad.js` reads one gamepad with the browser's standard mapping. The touch
  controls hide while it is used, and the next touch brings them back.
- `audio-worklet.js` plays the PCM from a short queue. It holds the queue's lowest
  point near 9 ms by changing the speed by up to 0.3%, raises that
  margin after a gap and lowers it again in quiet play. When a picture is late,
  a timer advances the game so that the sound still comes in time.
- `sw.js` keeps the page's files for playing offline. Each build is stored as a
  whole, and a new one takes over on the start page, never during a game.
- The site holds no commercial game files, only the official 10-minute demo that
  every public build contains. The player's own copy (loose DOS files, a zip or
  the GOG installer) is read in the browser and is not sent anywhere.
- On an iPhone a page on the Home Screen has its own storage, apart from
  Safari's: import the game there. Safari may delete a page's storage after a
  week without a visit.
- Menu, Measurements shows the picture rate, the engine's time per frame and the
  sound queue. Touch zone size and opacity, volume, nudging by
  shaking (iOS asks for the motion sensor) and side colour are under Settings.
