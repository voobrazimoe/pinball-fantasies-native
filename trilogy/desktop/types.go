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

// TabKey is the make code Tab sends to the core; 0 sends it as any other
// key (127), as Fantasies wants. Dreams switches tables with it (0x0F).
var TabKey uint8

// SideArrows sends the left and right arrows as their make codes, 0x4B and
// 0x4D. Without it they are any other key (127), which is all that Fantasies
// and Dreams want of them; Illusions' menu reads them.
var SideArrows bool

// ModifierKeys sends Caps Lock, Shift and Ctrl as their make codes. Without it
// they are any other key (127); Illusions' hidden greetings read them. They
// work the flippers either way.
var ModifierKeys bool

// The make codes that the keyboard layers give the keys above.
const (
	keyTab        = 0x0F
	keyCtrl       = 0x1D
	keyLeftShift  = 0x2A
	keyRightShift = 0x36
	keyCapsLock   = 0x3A
	keyLeftArrow  = 0x4B
	keyRightArrow = 0x4D
)

// makeCode turns a host key into the make code the core gets.
func makeCode(key int) uint8 {
	if key == keyTab {
		if TabKey == 0 {
			return 127
		}
		return TabKey
	}
	if (key == keyLeftArrow || key == keyRightArrow) && !SideArrows {
		return 127
	}
	switch key {
	case keyCtrl, keyLeftShift, keyRightShift, keyCapsLock:
		if !ModifierKeys {
			return 127
		}
	}
	return uint8(key)
}
