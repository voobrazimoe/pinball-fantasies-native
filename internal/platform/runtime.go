package platform

import (
	"fmt"
	"image"
	"os"
	"pinballfantasies/internal/diagnostics"
	"pinballfantasies/internal/engine"
	"pinballfantasies/internal/frontend"
	"pinballfantasies/internal/gameplay"
	"pinballfantasies/internal/settings"
	"runtime"
	"time"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
)

type PhysicsControls struct{ Left, Right, Down, Release, Tilt, MusicToggle bool }

// Core is a running game as the shared engine ABI sees it.
type Core = hostabi.Core

// pacer reports the host time of the next source tick, so a host that does
// not wait for the display can sleep until it.
type pacer interface{ Next() int64 }

// audioSourcer changes its value when the game switches music source; the
// host then clears queued PCM so the new source starts without old latency.
type audioSourcer interface{ AudioSource() any }

// ShowFrontend drives deterministic 60 Hz INTRO and unchanged 71 Hz table syncs.
func ShowFrontend(r *frontend.Runtime, duration time.Duration, device *AudioDevice, configDirectory string) error {
	return showFrontend(r, duration, device, configDirectory, nil)
}

// pumpHook is used only by the bounded native transition smoke.
func showFrontend(r *frontend.Runtime, duration time.Duration, device *AudioDevice, configDirectory string, pumpHook func(*hostWindow)) error {
	start := time.Now()
	clock := func() int64 { return int64(time.Since(start)) }
	e := engine.New(r, clock())
	return runCore(engineCore{e}, r.Frame(), clock, duration, device, configDirectory, pumpHook)
}

// engineCore adapts engine.Engine to Core, as cmd/pfengine does.
type engineCore struct{ *engine.Engine }

func (c engineCore) SetAction(a uint32, down bool) error {
	return c.Engine.SetAction(engine.Action(a), down)
}

func (c engineCore) State() hostabi.State {
	s := c.Engine.State()
	return hostabi.State{Tick: s.Tick, Mode: s.Mode, Table: s.Table, Suspended: s.Suspended, Done: s.Done, MouseActive: s.MouseActive, Gamepad: s.Gamepad, CRT: uint32(s.CRT)}
}

const (
	modePaused       = 6 // PF_MODE_PAUSED
	modeQuitQuestion = 7 // PF_MODE_QUIT_QUESTION
)

// runCore shows a game core in the host window until it is done, the
// window closes or duration (when nonzero) passes.
func runCore(core Core, first *image.RGBA, clock func() int64, duration time.Duration, device *AudioDevice, configDirectory string, pumpHook func(*hostWindow)) (err error) {
	defer func() {
		if e := core.Close(); err == nil {
			err = e
		}
	}()
	var fullscreen bool
	if configDirectory != "" {
		var err error
		if launched() {
			fullscreen, err = settings.LoadLauncherFullscreen(configDirectory)
		} else {
			fullscreen, err = settings.LoadFullscreen(configDirectory)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "Could not read fullscreen preference:", err)
		}
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	host, err := openHost(first)
	if err != nil {
		return err
	}
	defer host.Close()
	// CRT exists only where the presenter has its GPU shader.
	core.SetCRTSupport(host.presentCRT(settings.CRTOff))
	audit, err := openPacingLog()
	if err != nil {
		return err
	}
	defer audit.Close()
	noPresent := os.Getenv("PF12_NO_PRESENT") == "1"
	auditFullscreen := os.Getenv("PF12_AUDIT_FULLSCREEN") == "1"
	if fullscreen || auditFullscreen {
		if err := host.presentation.ToggleFullscreen(); err != nil {
			if auditFullscreen {
				return err
			}
			fmt.Fprintln(os.Stderr, "Could not restore fullscreen:", err)
		}
	}
	pace, _ := core.(pacer)
	source, _ := core.(audioSourcer)
	next := func() int64 {
		if pace != nil {
			return pace.Next()
		}
		return clock() + int64(time.Second/120)
	}
	state := core.State()
	done := false
	present := func() error {
		start := time.Now()
		frame := core.Frame()
		// Only a GPU presenter shows CRT; the core reports off everywhere else.
		host.presentCRT(settings.CRTMode(state.CRT))
		audit.mark("frame", start, host.presentation.IsFullscreen(), device)
		if noPresent {
			return nil
		}
		start = time.Now()
		err := host.presentFrame(frame, frame.Rect.Size())
		audit.mark("present", start, host.presentation.IsFullscreen(), device)
		return err
	}
	keys := hostKeys{}
	var held gameplay.Controls // as last given to the core
	suspended := false
	deadline := time.Now().Add(duration)
	pendingFullscreen := 0
	collect := func() error {
		if duration > 0 && time.Now().After(deadline) {
			done = true
			return nil
		}
		host.MouseActive(!state.Suspended && state.MouseActive)
		spring := func(down bool) error {
			held.Down = down
			return core.SetAction(hostabi.Spring, down)
		}
		for {
			e := host.Event()
			if e.kind == 0 {
				break
			}
			var err error
			switch e.kind {
			case 1:
				done = true
			case 2:
				switch keys.down(e.key, e.alt, e.repeat) {
				case dispatchKey:
					core.Key(uint8(e.key))
				case toggleFullscreen:
					pendingFullscreen++
				}
			case 3:
				// Down went up; a tap between two polls still launches.
				if !held.Down {
					err = spring(true)
				}
				if err == nil {
					err = spring(false)
				}
			case 4:
				keys.enterUp()
			case 5:
				keys.enterUp()
				held = gameplay.Controls{}
				err = core.Suspend()
			case 6:
				core.PlungerDelta(int32(e.mouseY))
			case 7:
				core.PlungerFire()
			case 8:
				err = core.Resume(clock())
			case 9:
				if e.key >= 0 && e.key <= 16 {
					b := 0
					if e.mouseY != 0 {
						b = 1
					}
					err = core.Gamepad(0, e.key, b)
				}
			case 10:
				if e.key == 4 || e.key == 5 {
					err = core.Gamepad(1, e.key, max(e.mouseY, 0))
				}
			case 11:
				err = core.Gamepad(3, 0, 0)
			case 12:
				err = core.Gamepad(2, e.key, 0)
			case 13:
				err = core.Gamepad(4, e.key, 0)
			}
			if err != nil {
				return err
			}
		}
		now := host.Controls()
		for _, a := range []struct {
			action    uint32
			now, last *bool
		}{{hostabi.Left, &now.Left, &held.Left}, {hostabi.Right, &now.Right, &held.Right}, {hostabi.Tilt, &now.Tilt, &held.Tilt}, {hostabi.Spring, &now.Down, &held.Down}} {
			if *a.now != *a.last {
				*a.last = *a.now
				if err := core.SetAction(a.action, *a.now); err != nil {
					return err
				}
			}
		}
		return nil
	}
	priorSource := any(nil)
	if source != nil {
		priorSource = source.AudioSource()
	}
	priorMode, priorTable := state.Mode, state.Table
	submitPCM := func(pcm []byte) error {
		if device == nil || done {
			return nil
		}
		return device.Queue(pcm)
	}
	// All due PCM reaches the host before any blocking presentation transaction.
	advance := func() error {
		if duration > 0 && time.Now().After(deadline) {
			done = true
		}
		if done {
			return nil
		}
		start := time.Now()
		if err := collect(); err != nil || done {
			return err
		}
		err := core.Advance(clock(), submitPCM)
		audit.mark("update", start, host.presentation.IsFullscreen(), device)
		if err != nil {
			return err
		}
		state = core.State()
		if state.Done {
			done = true
		}
		if priorMode != state.Mode || priorTable != state.Table {
			diagnostics.Printf("PF6: mode %d (table %d)\n", state.Mode, state.Table)
		}
		priorMode, priorTable = state.Mode, state.Table
		if device != nil {
			paused := state.Mode == modePaused || state.Mode == modeQuitQuestion
			if source != nil {
				if s := source.AudioSource(); s != priorSource {
					priorSource = s
					if !paused {
						device.Suspend(false)
					}
				}
			}
			if (paused || state.Suspended) != suspended {
				suspended = paused || state.Suspended
				device.Suspend(suspended)
			}
		}
		return nil
	}

	// GDI can block in multiple independent calls during a resized frame. Refill
	// deadlines that elapsed between those calls without recursively presenting.
	host.SetSourceTick(advance)
	host.SetModalTick(func() error {
		if done || clock() < next() {
			return nil
		}
		if err := advance(); err != nil {
			return err
		}
		if done {
			return nil
		}
		return present()
	})
	for {
		host.Pump()
		if pumpHook != nil {
			pumpHook(host)
		}
		if err := advance(); err != nil {
			return err
		}
		if done {
			return nil
		}
		// Shortcut makes are consumed during input collection, but the blocking
		// host transaction waits until every deadline already due has submitted PCM.
		// Recheck before each operation; never generate a future source tick.
		for pendingFullscreen > 0 {
			if err := advance(); err != nil {
				return err
			}
			if done {
				return nil
			}
			pendingFullscreen--
			if err := host.ToggleFullscreen(device); err != nil {
				return err
			}
			if configDirectory != "" {
				save := settings.SaveFullscreen
				if launched() {
					save = settings.SaveLauncherFullscreen
				}
				if err := save(configDirectory, host.presentation.IsFullscreen()); err != nil {
					fmt.Fprintln(os.Stderr, "Could not save fullscreen preference:", err)
				}
			}
		}
		// A transition may itself cross source deadlines. Refill before rendering.
		if err := advance(); err != nil {
			return err
		}
		if done {
			return nil
		}
		// A host that paces to the display blocks here until the refresh starts,
		// then shows the newest frame with every tick due by that moment.
		paced := !state.Suspended && host.WaitBeforePresent()
		if paced {
			if err := advance(); err != nil {
				return err
			}
			if done {
				return nil
			}
		}
		if err := present(); err != nil {
			return err
		}
		if state.Suspended {
			time.Sleep(time.Second / 60)
		} else if paced || host.WaitAfterPresent() {
			// Shown at a display refresh; the next pass advances every tick due by now.
		} else if remaining := time.Duration(next() - clock()); remaining > 0 {
			time.Sleep(remaining)
		}
	}
}
