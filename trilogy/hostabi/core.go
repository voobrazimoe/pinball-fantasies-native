// Package hostabi is the Go side of the engine ABI in abi.h. A game
// registers a loader for its Core; the exported pf_engine_* functions
// serialize host calls onto it. Building a game's engine package with
// -buildmode=c-archive or c-shared exports them.
package hostabi

import "image"

// Actions of pf_engine_set_action.
const (
	Left uint32 = iota
	Right
	Spring
	Tilt
)

// State is what pf_engine_state reports. Mode is one of the PF_MODE_*
// values; CRT is the profile the host should draw, 0 for none.
type State struct {
	Tick                         uint64
	Mode                         uint32
	Table                        uint32
	Suspended, Done, MouseActive bool
	Gamepad                      bool
	Pointer                      bool // the screen takes Pointer calls
	CRT                          uint32
}

// Core is a running game. Calls are serialized: no two run at once.
type Core interface {
	Close() error
	Suspend() error
	Resume(ns int64) error
	SetAction(action uint32, down bool) error
	// Key takes a DOS make code; hosts send each physical press once.
	Key(code uint8)
	Release()
	Gamepad(kind, a, b int) error
	PlungerDelta(delta int32)
	PlungerTarget(target int32)
	PlungerFire()
	// Advance runs the game to the host clock ns and hands each block of
	// 48 kHz stereo int16 PCM to pcm, which must not call back in.
	Advance(ns int64, pcm func([]byte) error) error
	// Frame is the last frame; it may be reused by the next Advance.
	Frame() *image.RGBA
	SetCRTSupport(supported bool)
	SetPresentation(fullTable bool)
	State() State
}

// MouseDelta delivers relative motion to games with a pointer. Games with
// only a plunger use vertical motion and ignore horizontal-only events.
func MouseDelta(core Core, dx, dy int32) {
	if pointer, ok := core.(interface{ MouseDelta(dx, dy int32) }); ok {
		pointer.MouseDelta(dx, dy)
	} else if dy != 0 {
		core.PlungerDelta(dy)
	}
}

// Pointer passes a finger on the frame to games with a pointer menu.
func Pointer(core Core, phase, x, y int32) {
	if touch, ok := core.(interface{ Pointer(phase, x, y int32) }); ok {
		touch.Pointer(phase, x, y)
	}
}

// Loader starts a game from its data folder, keeping settings and scores
// in the state folder, on host clock ns.
type Loader func(data, state string, ns int64) (Core, error)

var loader Loader

// Register sets the loader pf_engine_create uses. A game calls it once,
// from an init function of its engine package.
func Register(l Loader) { loader = l }

var hasOriginal func(dir string) bool

// RegisterOriginal sets how pf_find_original recognises the folder with the
// game's files, for hosts whose own import copies them.
func RegisterOriginal(has func(dir string) bool) { hasOriginal = has }

var importer func(chosen, root string) (string, error)

// RegisterImport sets what pf_import runs: it imports what the player chose
// below root and returns the data folder for the loader. An empty chosen
// asks for an earlier import, and "" without an error means there is none.
func RegisterImport(f func(chosen, root string) (string, error)) { importer = f }
