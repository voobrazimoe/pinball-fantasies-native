// Package desktop is the Windows and Linux host of the trilogy games: one
// window with a GPU or plain presenter, PCM output, keyboard, mouse and
// gamepads, driving a hostabi.Core. Windows talks to Win32 directly; Linux
// uses SDL2.
package desktop

import "github.com/voobrazimoe/pinball-fantasies-native/trilogy/modplayer"

const (
	rate          = modplayer.Rate
	bytesPerFrame = modplayer.BytesPerFrame
)

// Title is the window title; a game sets it before Run.
var Title = "Pinball"

// Controls are the held table keys a host reads at once.
type Controls struct{ Left, Right, Down, Tilt bool }

// CRT is a CRT profile as hostabi.State reports it; crtOff draws plain.
type CRT uint32

const crtOff CRT = 0

// Controller families of hostabi gamepad kind 4.
const (
	familyXbox        = 1
	familyPlayStation = 2
)

// StepControls are what ShowSteps hands a development loop each sync.
type StepControls struct{ Left, Right, Down, Release, Tilt, MusicToggle bool }

// LogDirectory, when set, is where opt-in host traces (PF12_INPUT_LOG) go.
var LogDirectory func() (string, error)
