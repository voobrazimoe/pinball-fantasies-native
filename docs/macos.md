# Native macOS host

The native macOS app is an Objective-C AppKit/Core Animation/AudioUnit host
around the existing Go engine and ABI 1 (`trilogy/hostabi/abi.h`). It lives on
`macos-arm64-host`. Original-backed validation and owner physical-Mac acceptance
are complete as recorded in [macOS validation](macos-validation.md). PR #1
remains unmerged for the owner to integrate. Android work has not started.

Supported targets: **macOS 13 or later**, with separate **Apple Silicon ARM64**
and **Intel x86_64** apps. Hosted ARM64 validation uses macOS 15; Intel gameplay
was accepted on the owner's MacBook. Universal binaries are not provided.
Public bundles are ad-hoc signed and not notarized. The published `v0.1.1`
release has Windows/Linux assets and checksums only; use these build instructions
until a later release actually publishes Mac assets.

## Build and CI

Build on an Apple Silicon Mac with Xcode or its matching command-line tools,
Go **1.27.1** (project policy), Python 3.12 or newer, and Git. The local Linux
checkout does not contain an Apple SDK; a Linux cross-build is not validation.

```sh
uname -m                         # must report arm64
sw_vers
xcodebuild -version
xcrun clang --version
go version
./tools/build_macos.sh
```

For an Intel bundle, run `./tools/build_macos.sh x86_64` on a Mac with the
Apple SDK. Go uses `darwin/amd64` and clang uses `x86_64`. The separate outputs are
`bin/macos-x86_64/`, `release/macos-x86_64/Pinball Fantasies.app` and
`release/macos-x86_64/PinballFantasies-x86_64.zip`; the Apple Silicon app is preserved.
The Intel app requires macOS 13 or newer and contains no commercial originals.
Run it on the Intel Mac and import the owner's original game files normally.
The script runs native executable/ABI tests only when host and target architecture
match. Cross-building on Apple Silicon verifies compile/link, architecture,
ad-hoc signature and bundle structure, but does not establish Intel runtime or
physical keyboard acceptance. Owner Intel acceptance is recorded separately;
hosted CI tests ARM64 and cross-builds/uploads the Intel package.

For input-lag investigation, launch the executable from Terminal with
`--pacing-log /path/to/report.csv`, then play with the built-in or attached
keyboard. The CSV records one summary per second: source ticks,
raster/draw/event counts and maximum timer gap, engine advance, frame copy, drawing,
event-queue delay and event-to-draw time. Event-to-draw waits for a source tick
after receipt; it measures layer submission completion, not physical screen scanout
or remote video latency. The log includes the build revision and timer policy;
the zip is also saved with its revision in the filename to distinguish test builds.
Normal launches do not open a log. `PF_PACING_LOG` also works.

The script selects Apple's compiler/SDK through `xcrun`, passes the SDK to cgo,
builds both `bin/macos/libpfengine.a` and `libpfengine.dylib`, and keeps the stable
`abi.h` alongside the Go-generated header. The app statically links the archive
using Apple's compiler and frameworks. It also builds a direct-Runner trace
oracle, native tests and portable C host tests, inspects `file`, `lipo` and
`otool`, checks the plist/bundle, ad-hoc signs, and packages:

```text
release/macos/Pinball Fantasies.app/
  Contents/Info.plist
  Contents/MacOS/pinballfantasies
  Contents/Resources/LICENSE.txt
  Contents/Resources/Go-LICENSE.txt
  Contents/Resources/Go-modules.txt
  Contents/Resources/Go-version.txt
  Contents/_CodeSignature/CodeResources
release/macos/PinballFantasies-arm64.zip
```

`.github/workflows/macos.yml` uses the documented standard **macos-15** Apple
Silicon runner, explicitly selects **Xcode 16.4**, pins Go 1.27.1, and fails if
`uname -m` is not `arm64`. Runner images can receive OS updates; the log reports
actual OS, Xcode, compiler and Go versions. Linux/Windows CI remains independent.
The native host build treats compiler warnings as errors.

Hosted CI requires shared Go tests, real Apple-built C archive/shared library,
asset-free ABI contract tests, native host tests, exact nearest-neighbour bitmap
pixels, ARM64 executable/bundle/signature checks, Intel cross-build checks, public payload scanning,
a bounded two-second AppKit synthetic-frame launch and clean termination, and
uploaded public ARM64 and Intel `.app` zips. Hosted WindowServer launch worked; the smoke is
bounded to 15 seconds and fails on crash/timeout. It does not import originals,
exercise a game, certify human-visible output or listen to audio.

The Go desktop CLI and `internal/platform` adapter target Linux/Windows; macOS
uses the C archive plus AppKit rather than introducing fake Go platform stubs.
CI runs every other Go package. Tests requiring absent originals/reference
captures explicitly skip. Those skips **do not satisfy** the original-backed
macOS conformance gate. Asset-free native C archive and loaded C shared-library tests check ABI version, missing-data errors
and every invalid-handle export; they do not claim successful gameplay replay.

## Local personal packages

```sh
python3 tools/build_personal_macos.py /absolute/path/to/originals
```

Builds both architectures by default; `--arch arm64` or `--arch x86_64` selects
one. Packages are written under `release/personal/macos-arm64/` and
`release/personal/macos-x86_64/`. They include the validated original game files
in the app's Resources/Data directory and import them into Application Support
on first launch without a file-selection dialog. Existing valid imports and
saved state are preserved. Originals remain read-only; scores/settings are
written outside the app. Personal payloads and archives stay in Git-ignored
local directories and are not uploaded by CI.

## Window, time and input

Core Animation presents an immutable copied RGBA8 CGImage in a child layer with
black bars and nearest-neighbour minification/magnification. AppKit uses
`updateLayer`, bypassing per-frame CPU drawing and scaling in `drawRect`.
Implicit animations are disabled for frame and geometry updates. Each image owns
its bytes because ABI frame retrieval can invalidate the borrowed pointer and
the compositor may still retain the previous frame.
The original 640×240 selector is presented as 640×480, matching desktop policy;
other framebuffers preserve their source aspect. No gameplay renderer changes.

A non-spinning 120 Hz strict, zero-leeway dispatch timer on the main queue supplies
`mach_absolute_time()` converted by `mach_timebase_info` to monotonic nanoseconds.
Integer conversion uses 128-bit arithmetic to avoid overflow. The Go Runner
owns 60/71 Hz scheduling and drains every due task. The host retrieves a new
frame only after a source tick advances; intervening 120 Hz polls do not rebuild
and copy identical rasters. Expose and resize events reuse the layer's retained
image. Keyboard event handlers also service already-due source ticks immediately
without forcing synchronous drawing or advancing future source ticks.
A foreground latency activity requests precise scheduling and ends on focus loss,
minimize/sleep or termination; the dispatch timer is stopped while inactive.
Presentation can skip frames without dropping source ticks. Resize and AppKit fullscreen do not change source
time or physical monitor modes. Option-Return and View → Toggle Full Screen
(Command-F) invoke native fullscreen, with a pending-command guard and native
restoration callbacks.

Native physical keycodes translate to the existing DOS makes. Left/right
Shift, Control and Option hold the corresponding flippers; Down pulls the
spring, its break releases, Return supplies the separate release edge, Space
holds tilt, and P/Escape/F1–F8 use shared pause/menu/start/quit semantics.
Command-Q remains the native quit shortcut. Repeats and duplicate keyDowns are
filtered. Cheat letters follow physical QWERTY make mapping, exactly as the
shared DOS key boundary; no cheat menu is added. Unknown ordinary keys map to
the shared generic resume/quit make.

Left Arrow and Right Arrow also hold the left and right flippers respectively.
Z and `/` provide the same left and right controls using physical key positions.
These alternate controls combine with sided Shift/Control/Option holds and clear
on focus loss. They support remote desktop input that omits modifier side
identity. In the observed Parsec session, both AppKit and CoreGraphics modifier
events used keycode zero with only aggregate flags; exact sided modifier input
cannot be recovered from those events. The original sided controls remain
available when the input source supplies modifier keycodes.

If the keyboard reports Shift sides opposite to the physical keys, enable
**View → Swap Left/Right Shift**. The per-Mac preference persists across app
launches and swaps only Shift contributors; Control, Option, Z, slash and arrows
retain their normal mappings. The timing header records the selected mapping.

Modifier-only input uses `flagsChanged`, public AppKit modifier-class flags and
the physical modifier keycode. When device side flags are present, their exact
snapshot determines the changed side instead of toggling it. This tolerates
duplicate events and reconciles a missed sibling release. Aggregate-only events
with a valid sided keycode retain their existing fallback. Timing logs include
modifier-only records (keycode, raw flags, tracked sides and flipper holds).
Physical side bookkeeping survives focus loss
while gameplay holds are cleared; an aggregate snapshot on focus transitions
clears classes released while inactive. Independent contributors are combined
before issuing held actions. Only a fresh press on the event's changed side can
start a new hold; unchanged siblings and stale releases after focus regain stay
cleared.
Fresh modifier makes also reach the shared generic pause/quit key semantics. Automated tests exercise both-side
press/release, mixed modifiers, repeat/shortcut suppression and ordered SNAIL
makes. Physical keyboard layouts/devices still need acceptance.

Mouse motion reads the native relative `kCGMouseEventDeltaY`, without screen-Y
strength, warp, disassociation or capture. It sends counts to `plunger_delta`;
only shared Go validity/physics decide canonical SpringPosition. The left button
sends one fire make until release. Mouse policy uses the engine's active-plunger
flag and the pointer being inside the key view. Paired `NSCursor hide/unhide`
calls apply only during that local context and restore on exit, focus loss,
pause/invalidity and shutdown. The pointer remains free to leave the view; no
permanent trap or global hiding is installed. Screen-edge limits and real mouse
sensitivity/cursor feel require physical acceptance.

Loss of app/key-window focus, minimization and system sleep suspend the engine,
clear host controls and stop/flush audio. Suspension applies the shared logical
pause. Regain/wake re-anchors using the monotonic clock, clears stale controls,
and leaves the game paused until ordinary input resumes it. No suspended wall
time is used for background catch-up. Fullscreen uses the same native focus
notifications; its physical multi-display behaviour remains unverified.

## Audio

Each synchronous Go PCM callback copies 48,000 Hz stereo signed 16-bit samples
into a fixed one-second single-producer/single-consumer ring. The main thread is
the sole engine caller. The AudioUnit realtime callback only consumes that ring,
fills silence on underrun, and never allocates, waits, logs or calls Go.
`DefaultOutput` is configured for the engine format and performs any conversion
required by the hardware; neither device rate nor callback cadence controls game
or tracker time. Left/right channel order is retained.

Pause/focus loss stop the AudioUnit before resetting queued PCM; resume starts
with fresh source output. Default-output-device changes are delivered to the
main queue, where the unit is closed/reopened without modifying game state.
Queue copying never waits on the audio device. A full ring drops remaining PCM
and counts it; source updates still run. After that Advance, the main thread
stops/flushes stale PCM and restarts from subsequent source output. This prevents
slow-device catch-up from blocking AppKit input. Underruns/dropped frames are
logged at shutdown. This bounded failure policy is not a claim of underrun-
free output. Real device output, sustained cadence and route recovery remain
physical-Mac acceptance items.

## Import and persistence

The public bundle contains no commercial files and offers only native import
until valid owner-supplied originals exist. NSOpenPanel accepts the containing
folder or a file within it. A folder above it, a CD image, a GOG
installation or a GOG installer works too: what is packed is unpacked into a
temporary folder in Application Support first. The required set is INTRO.PRG, INTRO.MOD, MOD2.MOD,
and TABLE1–4.PRG/MOD. PINBALL.CFG is copied when present, and so are TABLE1–4.HI
for the full game: like on Windows/Linux they are read-only score seeds, and
native scores are saved in State. Executables, drivers and unrelated files are not
copied. Names are matched case-insensitively, also on case-sensitive volumes;
several case variants of one name are rejected as ambiguous, and copies get the
canonical upper-case DOS names.

Files must be regular, non-symlink inputs. A sibling staging directory receives
the allowlisted copies. Validation creates/destroys a temporary ABI engine,
using the shared consumed-data layout, decoder and settings semantics. Runtime
import does not require pinned whole-file hashes or an unchanged CFG. Only a fully validated
set is moved/replaced as app-owned Data; a failed import preserves the previous
set. Arbitrary external paths are no longer needed after import. No files are
downloaded. Native tests check staged replacement, missing files, symlinks,
failed ABI validation and the whitelist.

Foundation chooses the user-domain application support directory:

```text
~/Library/Application Support/PinballFantasies/Data/
~/Library/Application Support/PinballFantasies/State/PINBALL.CFG
~/Library/Application Support/PinballFantasies/State/TABLE1.HI … TABLE4.HI
```

Explicit Data/State paths go to the existing ABI. Settings/high-score encodings,
factory defaults, save/restart behaviour and hotseat semantics remain shared Go
code. State never targets CWD, originals or `.app`. Automated staged-import and
save/restart checks passed; the owner accepted real Mac gameplay. See the
[validation record](macos-validation.md) for the tested scope.

## Original-backed Mac validation and manual acceptance

Original-backed replay/native journeys and physical Mac gameplay/input acceptance
are recorded as complete in [macOS validation](macos-validation.md). To rerun the
local original-backed gates on Apple Silicon with Go 1.27.1 and an owner-supplied
directory of pristine PRG/MOD reference inputs:

```sh
python3 tools/validate_macos_originals.py --data /absolute/path/to/originals
```

PINBALL.CFG is optional mutable user state and need not match a pristine hash.
The required pinned payload is INTRO.PRG, INTRO.MOD, MOD2.MOD and TABLE1–4.PRG/MOD.
All supplied PRG/MOD files and any supplied CFG are hashed before and after
validation, including failed runs. Tests receive temporary copies; CFG is never
a writable symlink to external settings. A missing CFG gets default settings only
in temporary storage.

This command refuses non-Mac/non-arm64 hosts, checks the pinned PRG/MOD hashes,
builds with Apple tools, runs the actual C-library direct-Runner comparison for
all four tables in SOFT/OFF (including cheats/lifecycle/PCM/frame checkpoints),
runs native four-table journeys in HARD/MEDIUM/SOFT/OFF, with NORMAL and HIGH resolution, runs shared Go tests in
a clean asset-free temporary checkout, exercises shared settings
and high-score restart validation, scans the app for original blocks, and checks
that original inputs are unchanged. Original-backed tests use isolated staged
inputs; the shared asset-free suite skips absent originals/reference captures
with reasons. Historical independent fixtures absent from the public checkout
are outside this gate. It never uploads commercial inputs. Preserve its output as
local acceptance evidence; do not put originals in Git or Actions artifacts.

For future releases or broader hardware coverage, use this physical-Mac
regression checklist. The accepted release does not claim exhaustive testing of
every device, display topology or sleep duration:

- Actual visible framebuffer/window rendering, resize/aspect/crisp pixels and
  every table in HARD, MEDIUM, SOFT and OFF/full-table at NORMAL and HIGH resolution.
  HARD is the scrolling label exposed by shared settings (the task called it HIGH).
- Keyboard feel, held/released controls, hotseat, pause/quit, original cheat
  sequences, and sided modifiers on real hardware/layouts.
- Relative mouse-plunger feel, one-shot fire, source-invalid input discard,
  cursor hide/restore, leaving the view and focus loss.
- Real CoreAudio output, channel order, underruns, pause/resume, prolonged
  suspension, system sleep/wake and default-output-device changes.
- Native fullscreen entry/restoration on one and multiple displays, with no
  display-mode switch or unwanted held controls.
- NSOpenPanel interactive import, cancellation, corrupt/missing files and
  independence from the selected external folder after successful import.
- Settings/high-score persistence across real app launches from different CWDs,
  with writes confined to Application Support and no changes inside `.app`.

The owner has accepted the macOS host. PR #1 remains ready for review and
unmerged until owner integration; this documentation pass publishes no new
release/tag and starts no Android work.

## Signing

CI uses `codesign --sign -` and verifies the ad-hoc signature. It has no Developer
ID credentials and performs no notarization. Wider distribution would require
an actual Developer ID certificate/private key, appropriate hardened-runtime
signing configuration and Apple notarization credentials/submission/stapling,
followed by Gatekeeper testing. Ad-hoc build artifacts may require owner approval
in macOS security UI. Physical gameplay acceptance is complete, but Developer
ID signing/notarization and unrestricted distribution have not been performed.
