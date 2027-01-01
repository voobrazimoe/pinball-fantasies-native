// Package engine is the small serialized native-host contract over source.Runner.
package engine

import (
	"errors"
	"image"
	"os"
	"pinballfantasies/internal/frontend"
	"pinballfantasies/internal/gamepad"
	"pinballfantasies/internal/gameplay"
	"pinballfantasies/internal/settings"
	"pinballfantasies/internal/source"
	"strings"
	"time"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/headphones"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/overlay"
)

type Action uint32

const (
	Left Action = iota
	Right
	Spring
	Tilt
)

// Engine operations, including Frame and PCM sinks, must be serialized by the
// host. A PCM sink may copy/enqueue samples but must not reenter the engine.
type Engine struct {
	runner      *source.Runner
	now         time.Time
	last        int64
	held        gameplay.Controls
	pad         *gamepad.Input
	padFrame    *image.RGBA
	mouse       gameplay.Mouse
	delta       int
	fire        bool
	fullTable   bool
	touchSet    bool
	touchTarget int
	// the CRT profile's name shows for a moment when S (or F5) changes it
	notice      overlay.Notice
	noticeFrame *image.RGBA
	crt         settings.CRTMode
	crtSeen     bool
	musicPicks  int // the M presses already shown
	viewPicks   int // the V presses already shown
	headPicks   int // the H presses already shown
	snapshots   *snapshots
	headphones  headphones.Mixer
}

func Load(data, state string, ns int64) (*Engine, error) {
	if ns < 0 || state == "" {
		return nil, errors.New("nonnegative clock and state directory required")
	}
	load := func() (*frontend.Runtime, error) {
		return frontend.LoadConfigured(data, frontend.FileStore{Directory: state, SeedDirectory: data}, &settings.Store{Directory: state, SeedDirectory: data, Text: os.Getenv("RECOMPLAUNCHER_DATA") != ""})
	}
	rt, err := load()
	if err != nil {
		return nil, err
	}
	e := New(rt, ns)
	if err := e.EnableSnapshots(state, load); err != nil {
		return nil, err
	}
	return e, nil
}

// New wraps an existing authoritative runtime; desktop hosts can keep using
// source.Runner directly. No second implementation of source scheduling exists.
func New(rt *frontend.Runtime, ns int64) *Engine {
	e := &Engine{now: time.Unix(0, ns), last: ns, pad: gamepad.New()}
	rt.ReuseFrames = true // Frame borrows the framebuffer until the next call.
	e.runner = source.New(rt, func() time.Time { return e.now })
	return e
}
func (e *Engine) submit(edge gameplay.Controls) {
	held := e.controls()
	edge.Left, edge.Right, edge.Down, edge.Tilt = held.Left, held.Right, held.Down, held.Tilt
	e.runner.Submit(frontend.Input{Gameplay: edge})
}
func (e *Engine) SetAction(a Action, down bool) error {
	if a > Tilt {
		return errors.New("unknown action")
	}
	if e.runner.Suspended {
		return nil
	}
	e.controls() // Reconcile a screen change before examining controller holds.
	var edge gameplay.Controls
	switch a {
	case Left:
		e.held.Left = down
	case Right:
		e.held.Right = down
	case Spring:
		edge.Release = e.held.Down && !down && !e.pad.Controls().Down
		e.held.Down = down
	case Tilt:
		e.held.Tilt = down
	}
	e.submit(edge)
	return nil
}

// Key is an original logical DOS make code, never a native OS keycode.
// Hosts suppress OS repeats and submit each physical make once.
func (e *Engine) Key(code uint8) {
	e.runner.Submit(frontend.Input{Gameplay: e.controls(), Keys: e.keys(frontend.Key(code))})
}

// keys tells the options, by the key itself, that the host shows the whole
// table. So a suspended game's replay needs no more than the keys.
func (e *Engine) keys(keys ...frontend.Key) []frontend.Key {
	if e.fullTable && e.runner.Runtime.Model.Mode == frontend.Options {
		for i, k := range keys {
			if k == frontend.Enter || k == frontend.Space {
				keys[i] = frontend.WholeSelect
			}
		}
	}
	return keys
}
func (e *Engine) Release() {
	e.controls()
	e.submit(gameplay.Controls{Release: !e.pad.Controls().Down})
}
func (e *Engine) MouseActive() bool {
	return !e.runner.Suspended && e.runner.Runtime.Model.MousePlungerActive()
}

// PlungerDelta takes raw relative vertical counts (eight counts per source
// adjustment), discarded outside SPRING_VALID. Magnitude cannot speed charging.
func (e *Engine) PlungerDelta(delta int32) {
	if e.MouseActive() {
		e.delta += int(delta)
	} else {
		e.clearMouse()
	}
}

// PlungerTarget is an additive touch-only absolute charge input. It is latched
// until the next source task, never applied directly to a table from host code.
func (e *Engine) PlungerTarget(target int32) {
	if !e.MouseActive() {
		e.clearMouse()
		return
	}
	if target < 0 {
		target = 0
	}
	if target > 32 {
		target = 32
	}
	e.touchTarget = int(target)
	e.touchSet = true
}
func (e *Engine) PlungerFire() {
	if e.MouseActive() {
		e.fire = true
	}
}
func (e *Engine) clearMouse() { e.mouse.Clear(); e.delta = 0; e.fire = false; e.touchSet = false }
func (e *Engine) Suspend() error {
	e.pad.Focus(false)
	e.held = gameplay.Controls{}
	e.clearMouse()
	if err := e.runner.LoseFocus(); err != nil {
		return err
	}
	e.saveSnapshot()
	return nil
}
func (e *Engine) clock(ns int64) error {
	if ns < e.last {
		return errors.New("monotonic clock moved backwards")
	}
	e.last = ns
	e.now = time.Unix(0, ns)
	return nil
}
func (e *Engine) Resume(ns int64) error {
	if err := e.clock(ns); err != nil {
		return err
	}
	if e.runner.Suspended {
		if e.snapshots != nil {
			e.snapshots.remove() // the game goes on in this process
		}
		e.pad.Focus(true)
		e.held = gameplay.Controls{}
		e.clearMouse()
		e.runner.Resume()
	}
	return nil
}
func (e *Engine) Advance(ns int64, pcm func([]byte) error) error {
	if err := e.clock(ns); err != nil {
		return err
	}
	err := e.runner.Advance(func() {
		if !e.MouseActive() {
			e.clearMouse()
		}
		e.submit(gameplay.Controls{MouseY: e.mouse.Motion(e.delta), MouseFire: e.fire, TouchSet: e.touchSet, TouchTarget: e.touchTarget})
		e.touchSet = false
		e.delta = 0
		e.fire = false
	}, func(sound []byte) error {
		e.headphones.On = e.runner.Runtime.Model.Settings.Headphones != 0
		e.headphones.Process(sound)
		if pcm == nil {
			return nil
		}
		return pcm(sound)
	})
	e.noticeCRT(ns)
	if m := e.runner.Runtime.Model; m.MusicPicks != e.musicPicks {
		e.musicPicks = m.MusicPicks
		e.notice.Show(m.MusicMode.Notice(), ns)
	}
	if m := e.runner.Runtime.Model; m.HeadphonesPicks != e.headPicks {
		e.headPicks = m.HeadphonesPicks
		e.notice.Show("HEADPHONES "+strings.TrimSpace(m.Settings.Values()[9]), ns)
	}
	if m := e.runner.Runtime.Model; m.ViewPicks != e.viewPicks {
		e.viewPicks = m.ViewPicks
		switch {
		case m.Settings.ScrollMode == settings.ScrollOff:
			e.notice.Show("FULL TABLE", ns)
		case !e.fullTable: // a tall screen shows the whole table anyway
			e.notice.Show("SCROLLING", ns)
		}
	}
	return err
}

// noticeCRT shows the CRT profile's name when it changed.
func (e *Engine) noticeCRT(ns int64) {
	m := e.runner.Runtime.Model
	if !m.CRTAvailable {
		return
	}
	if c := m.Settings.CRT; !e.crtSeen || c != e.crt {
		if e.crtSeen {
			e.notice.Show("CRT "+strings.TrimSpace(m.Settings.Values()[5]), ns)
		}
		e.crt, e.crtSeen = c, true
	}
}

// Frame borrows the runtime framebuffer. Valid until the next mutating engine
// operation or Frame call. The caller must not write it or use it concurrently.
func (e *Engine) Frame() *image.RGBA {
	m := e.runner.Runtime.Model
	frame := e.runner.Runtime.FramePresentation(e.fullTable)
	var hints []gamepad.Hint
	if m.Settings.PadHints != 0 {
		hints = gamepad.Hints(m.Mode, e.MouseActive(), m.PlayerSelectionOpen(), m.Demo)
	}
	result := gamepad.Overlay(e.padFrame, frame, e.pad, hints)
	if result != frame {
		e.padFrame = result
	}
	return e.notice.Over(&e.noticeFrame, result, e.last)
}

type State struct {
	Tick                         uint64
	Mode                         uint32
	Table                        uint32
	Suspended, Done, MouseActive bool
	Gamepad                      bool
	CRT                          settings.CRTMode
}

func (e *Engine) State() State {
	m := e.runner.Runtime.Model
	return State{Tick: e.runner.Ticks, Mode: uint32(m.Mode), Table: uint32(m.Selected), Suspended: e.runner.Suspended, Done: e.runner.Done, MouseActive: e.MouseActive(), Gamepad: e.pad.Connected(), CRT: m.DisplayCRT()}
}

// Close completes the shared frontend shutdown, including settings persistence.
func (e *Engine) Close() error {
	// Closing a suspended app (the system ending a background activity)
	// keeps its snapshot; closing a running game is quitting it.
	if e.snapshots != nil && !e.runner.Suspended {
		e.snapshots.remove()
	}
	e.held = gameplay.Controls{}
	e.clearMouse()
	e.runner.Suspend()
	e.runner.Submit(frontend.Input{Close: true})
	return e.runner.Advance(nil, nil)
}

// Next is the host clock of the next source tick, for hosts that sleep
// until it instead of waiting for the display.
func (e *Engine) Next() int64 { return e.runner.Next.UnixNano() }

// AudioSource changes when the music source changes (intro, a table).
func (e *Engine) AudioSource() any { return e.runner.Runtime.AudioSource() }

// SetPresentation changes only subsequent frame composition.
func (e *Engine) SetPresentation(full bool) { e.fullTable = full }

// SetCRTSupport tells the frontend whether the host draws CRT profiles on its
// GPU. Without it the CRT option is hidden and State reports CRT off.
func (e *Engine) SetCRTSupport(supported bool) { e.runner.Runtime.Model.CRTAvailable = supported }
