# Architecture

The project has one shared native game implementation with platform-specific host backends.

`cmd/pinballfantasies` starts the frontend and table runtime. `internal/source` owns deterministic source progression. The Linux and Windows host lives in `trilogy/desktop`, shared with the other trilogy games: it owns OS event polling, native input translation, gamepads, windowing, the GPU presenter and audio-device queues, and drives the game through the same `hostabi.Core` interface as the macOS and Android hosts (`internal/engine.Core` for Fantasies). Linux uses SDL2; Windows uses native Win32, OpenGL/GDI and waveOut APIs. `internal/platform` keeps the Fantasies data folders, launcher import, writable storage and development views. macOS starts in `trilogy/hosts/macos/main.m` (shared with the other trilogy games; `hosts/macos` keeps the Fantasies storage, `game.h` and tests), using AppKit/Core Animation/AudioUnit and the shared engine through `cmd/pfengine` ABI 1; it does not use the Go desktop CLI or `internal/platform` adapter.

## Where to change a feature

| Feature | Fantasies owner | Shared code used by the hosts |
| --- | --- | --- |
| Keyboard and held controls | `internal/frontend/keys.go` names the DOS make codes and passes each one to the screen that is showing. `internal/engine/engine.go` queues make codes and merges flipper, nudge and plunger actions. | `trilogy/desktop` and the native hosts translate devices. `trilogy/gamepad` handles controller input. |
| Screens | One file per screen in `internal/frontend`, listed below, with its keys, its tick and its frame. `frontend.Model.Update` orders close, focus loss, input and one screen tick. | `trilogy/hostabi.Core` is the boundary for input, time, frames and PCM. |
| CRT | `internal/frontend/crt.go` owns the S key and checks host support. `internal/settings` holds the saved selection. `engine.noticeCRT` shows a change. | `trilogy/crt` supplies profiles and shaders. The platform presenter applies the active profile. |
| PAD HINTS, the panel with the gamepad's buttons | `internal/gamepad` lists and draws them; `internal/engine/engine.go` leaves them out when the option is off. | |
| HEADPHONES, H key | `internal/frontend/headphones.go` owns the key. `internal/engine/engine.go` passes the finished sound through it. | `trilogy/headphones` softens the stereo. |
| ROTATE | `internal/frontend/turn.go` owns the setting and the view that comes with it. | `trilogy/hostabi/turn.go` has the interface; the presenters in `trilogy/desktop` and `trilogy/hosts/macos` turn the picture after the CRT profile. |
| Settings and scores | `internal/settings` reads and writes settings. `frontend/storage.go` handles settings save requests and write failures. `frontend/score_entry.go` inserts a score, and `frontend/scores.go` owns score storage. | `trilogy/settings` and `trilogy/storage` supply shared settings and file operations. Each host chooses the game’s data and state directories. |
| Music and effects | `frontend/music.go` cycles the music mode with the M key. `internal/audio` owns Fantasies tracker playback and effects. `internal/tablemusic` holds the jingle, music option and mute code of all four tables; each table's `audio.go` gives its module positions. `internal/engine` displays the notice and delivers PCM. | `trilogy/music` defines the mode order and names. The host queues PCM to its audio device. |
| Loading game data | `frontend/load.go` reads an installation, detects its layout and binds the four tables. `frontend/demo.go` does the same for the 10-minute demo. | `trilogy/launch` offers the import when no data is found. |
| Blinking lamps and table tasks | `internal/tablelogic` holds what the four tables share: `flash.go`, the task list, jingle clock and decimal scores. The rules stay in each table package. | |

Paths prefixed with `frontend/` above are relative to `internal/`. Each game interprets its own screen state. A third game can implement `hostabi.Core` and reuse the presenters, settings and storage without adopting the Fantasies selector or table lifecycle.

### Screens

| File in `internal/frontend` | Screen |
| --- | --- |
| `startup.go` | Startup pictures and their fades |
| `selector.go`, `sidebar.go` | Table pictures and the sidebar information |
| `selector_text.go` | Text and high-score pages between the pictures |
| `closing.go` | The demo launcher's exit text |
| `options.go` | Options |
| `attract.go`, `cheats.go` | A loaded table before a game, the original cheat words |
| `play.go` | Starting players and the game in progress |
| `pause.go` | Pause and the quit question |
| `score_entry.go` | Game over and initials |

`render.go` selects the screen's frame. `text.go` draws the INTRO font and `table_matrix.go` puts frontend text on a table's matrix display.

### Keyboard by screen

| Key | Context and action |
| --- | --- |
| S | During play or pause, cycle and save CRT if the host supports it. At initials it enters S. In attract it reaches the original cheat decoder. Without CRT support the ordinary screen handler receives S. |
| H | During play or pause, switch and save HEADPHONES. Elsewhere it is a letter. |
| M | During play, cycle music and jingles, jingles only, effects only. At initials it enters M. |
| P | During play, pause once the resume delay expires. In pause, an ordinary key resumes. Focus loss always requests pause during play. |
| Esc | Leave selector or closing text. Leave options after its input fade. In full-game play, abort to attract when the chute is ready. From attract or pause, open quit confirmation. Y confirms. |
| F1–F4 | Select a table in the selector. The demo accepts F1 and starts one player. |
| F5 | Open options from the selector. On a selector text page the transition waits for its fade. |
| F1–F8, Enter | Attract starts the requested number of players, or one with Enter unless the previous game had eight. During the initial player-selection window, F1–F8 select the count and Enter adds one, up to eight. |
| Enter, Space, ↑, ↓ | Enter and Space advance selector pages or shorten the text hold. Space skips startup. In options the arrows select a row and Enter or Space activates it. |
| Tab | Fantasies has no next-table action. Desktop hosts pass the ordinary key to the game, which can resume a pause. Dreams opts into the Tab make code for table switching. |

`internal/assets` and `internal/physics` validate and decode the user-supplied DOS data. `internal/partyland`, `internal/speeddevils`, `internal/gameshow` and `internal/stones` implement table-specific rules and state machines in Go. Shared scoring, task scheduling and timing helpers live under `internal/tablelogic`.

The 10-minute Party Land demo that players get is `internal/partyland/timed_demo.go`. The `research_demo_*.go` files beside it are the earlier bounded reconstruction of the DOS demo. They build only with the `dmoimpl1` or `demodev` tag, and serve as evidence and as a cross-check of the shipped demo.

`internal/audio` decodes and renders the original tracker/module data and effects. Music is panned like the Amiga original (voices 0/3 left, 1/2 right) although the DOS version played it in mono: the DOS and Amiga module files are byte-identical, and the stereo routing is a deliberate choice. `internal/presentation` renders the matrix display and table presentation from typed native state plus records decoded from the supplied PRG data.

Multiplayer is implemented as a hot-seat session around a single active table engine. Up to eight player records preserve the source-persistent per-player fields; ball-local and transient table state is reset at the same lifecycle boundaries as the original game. Player handoff loads the incoming record before the next launch, including its pre-launch matrix presentation.

`internal/source.Runner` is a concrete, host-independent state object around `frontend.Runtime`. Its injected monotonic `Now` function and next deadline preserve the existing integer-duration cadence: INTRO advances at 60 Hz, table modes at 71 Hz, with the cadence selected before each update. `Submit` snapshots held logical controls and accumulates one-tick edges. `Advance` updates every due source tick and delivers its PCM to a sink before returning. The latest framebuffer is available through `Frame`. Presentation may omit intermediate frames; it must never omit source updates or their PCM. The Linux SDL host presents through an accelerated renderer with vsync when the driver offers one, falling back to the software renderer: present waits for the display, the next loop iteration advances every tick that became due meanwhile, and only the newest frame is shown. On Windows, GDI output to a DWM-composited window is already synchronized by the compositor. The runner has no SDL, Win32, AppKit, window, fullscreen, filesystem or audio-device dependency.

The desktop adapter still drains due ticks before fullscreen transactions and before presentation. Win32's source callback also refills PCM between blocking GDI operations, without recursively presenting. The host controls its audio queue, flush/suspend policy and fullscreen/window transactions; these do not define source time.

`internal/gameplay.Controls` is the shared gameplay boundary: left/right flipper holds, nudge hold, plunger pull/release, relative spring adjustment and mouse fire edge. `physics.Inputs` aliases this logical value. Frontend DOS make codes remain for selector/options/initials and pause/quit interactions. The legacy frontend replay fields remain compatible, but desktop hosts submit `Gameplay`. Sided Win32 Shift/Ctrl/Alt reconciliation, SDL scancodes and AppKit modifier keycodes/flags remain in their respective host files. macOS combines sided Shift/Control/Option holds with Z/slash and arrow alternatives; its persistent Shift-side correction affects only native host input.

The mouse plunger restores original MS-DOS behaviour, rather than adding a new gameplay feature. The behavioural oracle is `FANTASIE.ASM`: `INIT_MOUSE`, `SPRINGSTEEN`, `SPRINGIT`, `SPRINGUP`, `SPRINGPOS`, `SPRING_VALID`, `MOUSETOTAL=2` and `MOUSEMIDDLE=1`. The host adapter translates relative counts using the original vertical ratio (64 mickeys per eight positions); `SPRINGSTEEN` adjusts spring position by at most one per source task, down to pull and up to relax, bounded to 0..32. A left-button press schedules `SPRINGUP` on the following source task, using an edge so holding the button cannot repeatedly fire. Both devices use the same `physics.Game.SpringPosition`; the shared spring helper calls each table's existing `Release` callback, preserving canonical `physics.Game.Release(charge, jitter)` arithmetic, spring reset and sound. Mouse controls have no effect outside a valid plunger; keyboard timing remains unchanged.

Linux consumes unscaled SDL relative Y motion and left-button presses. Relative mode is enabled only during active gameplay in the chute, and released on focus loss or leaving that context. Windows registers a native raw mouse device and consumes foreground `WM_INPUT`, excluding absolute pointer devices; it hides the normal pointer only on client hits during active mouse-plunger play, using `WM_SETCURSOR` and `SetCursor`. Mode/focus transitions refresh a stationary client pointer. It does not capture, confine, warp or recenter the pointer and does not use the global `ShowCursor` counter. The macOS host consumes native relative mouse deltaY and button events only while the plunger is active and the pointer is inside the focused view; it hides/restores the cursor without capture or warping. No backend derives sensitivity from client coordinates, DPI, scrolling, framebuffer size or window size. No cursor is added to the framebuffer.

`Suspend` clears held controls, queued gameplay edges and pending mouse fire without updating the game or tracker. `Advance` does nothing while suspended; a close request can still complete shutdown. `Resume` clears input and re-anchors the next deadline to the current monotonic time, so elapsed suspended wall time never causes catch-up. Desktop focus loss additionally submits the existing frontend focus-loss pause request and suspends source advancement. Focus gain re-anchors the clock but leaves the game's pause in place until the existing resume key. Hosts may suspend/flush their audio devices independently. No game/tracker state is rewritten merely to implement suspension.

### Suspended game

When the system ends an app in the background, as Android does, the game in progress would be lost. `internal/engine` keeps it in a single-use suspend snapshot, not a save: `Engine.Suspend` writes `suspended-game.pfs` in the state directory when a game is in progress (play, pause, game over or initials), `Resume` removes it because the game goes on in the same process, and the next launch reads and removes it before anything else. There is no way to load it on demand or to go back in time. `Close` of a running game removes it, since that is quitting; `Close` while suspended keeps it. Every host gets this through the engine; the Linux and Windows host enables it with the options directory.

The game is deterministic, so the snapshot holds the settings and high scores the process started with and a journal of every input `source.Runner` handed to the runtime since launch (`source.Journal`, run-length encoded). The next launch replays it into a fresh runtime with tracker mixing switched off (`modplayer.Silence`, which advances players exactly as mixing would) and without drawing, about a few hundred thousand ticks per second, then compares a digest of the whole frontend model (`stateHash`) with the one taken at suspension. Only an exact match is shown, as the paused game; otherwise the launch starts normally. Output buffers and drawing caches are left out of the digest (`drawnOnly`): flipper art is drawn as deltas from the last drawn frame, so the first frames after a restore can differ there until the flippers move. A journal longer than three hours of input is not written.

The tiny `internal/engine` facade and `cmd/pfengine` C ABI expose this same Runner to foreign hosts. See [native engine ownership, timing, threading and conformance](native-engine.md). The Objective-C macOS ARM64/x86_64 host in `hosts/macos` uses ABI 1 with Core Animation presentation and AudioUnit buffering. Immutable framebuffer copies are submitted to layers without synchronous CPU drawing in key handlers; source ticks and audio remain governed by the shared Runner. Native fullscreen uses Option-Return or Command-F/the View menu. Originals are imported into `~/Library/Application Support/PinballFantasies/Data/`, with writable settings/scores in the sibling `State/` directory. Original-backed and owner physical-Mac acceptance are recorded in [macOS validation](macos-validation.md); see [macOS build and usage](macos.md). The Android host, shared in `trilogy/hosts/android` with the Fantasies app in `hosts/android`, uses the same ABI 1 engine through JNI, with GLES presentation and Oboe audio; see [Android usage](android.md). No second game implementation is introduced.

The public repository contains no DOS/x86 execution path. Original game files are read only as data containers and are never executed.
Matrix pixels belong to source scheduling. The shared presentation layer retains
VGA dot memory, CODE2 digit/comma caches, countdown seconds/phase and scroll
phase. Routine completion, accepted replacement and idle score restoration have
separate source ownership. A lost match reaches the table's source clear and
`_CHECK_HIGH`; the frontend visits high-score qualification one player per sync,
then resumes the installed matrix program and demo task. Game-over presentation
continues DEMOMODE NODOT with retained memory. DOADDTASK clobbers BX in
`_2_DEMO_MODE`, so HU_ reads the following task slot instead of installing
the adjacent long wait. The source AFTERDEMOMODETS program then presents the game-over text and
player scores on their original source visits.
