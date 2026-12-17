//go:build linux || windows

package platform

import (
	"image"
	"pinballfantasies/internal/engine"
	"pinballfantasies/internal/frontend"
	"pinballfantasies/internal/settings"
	"time"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/desktop"
)

// The window, presenter, audio, keyboard, mouse and gamepads are the shared
// trilogy desktop host; this package keeps Fantasies' data folders, launcher
// and development views.
func init() {
	desktop.Title = "Pinball Fantasies"
	desktop.LogicalSize = logicalSize
}

// logicalSize shows the original 640x240 selector with doubled scanlines;
// other presentations keep their framebuffer aspect.
func logicalSize(frame image.Point) image.Point {
	if frame == image.Pt(640, 240) {
		return image.Pt(640, 480)
	}
	return frame
}

type (
	AudioDevice     = desktop.AudioDevice
	PhysicsControls = desktop.StepControls
)

func OpenAudio() (*AudioDevice, error) { return desktop.OpenAudio() }

// ShowFrontend drives deterministic 60 Hz INTRO and unchanged 71 Hz table syncs.
// With load, a game left suspended in configDirectory is restored, and the
// game in progress is kept there whenever the window loses focus.
func ShowFrontend(r *frontend.Runtime, load func() (*frontend.Runtime, error), duration time.Duration, device *AudioDevice, configDirectory string) error {
	return showFrontend(r, load, duration, device, configDirectory, nil)
}

// hook is used only by the bounded native host journeys.
func showFrontend(r *frontend.Runtime, load func() (*frontend.Runtime, error), duration time.Duration, device *AudioDevice, configDirectory string, hook func(desktop.Window)) error {
	start := time.Now()
	clock := func() int64 { return int64(time.Since(start)) }
	o := desktop.Options{Clock: clock, Duration: duration, Audio: device, Hook: hook}
	if configDirectory != "" {
		o.LoadFullscreen = func() (bool, error) {
			if launched() {
				return settings.LoadLauncherFullscreen(configDirectory)
			}
			return settings.LoadFullscreen(configDirectory)
		}
		o.SaveFullscreen = func(fullscreen bool) error {
			if launched() {
				return settings.SaveLauncherFullscreen(configDirectory, fullscreen)
			}
			return settings.SaveFullscreen(configDirectory, fullscreen)
		}
	}
	e := engine.New(r, clock())
	if load != nil && configDirectory != "" {
		if err := e.EnableSnapshots(configDirectory, load); err != nil {
			return err
		}
	}
	return desktop.Run(engine.Core{Engine: e}, e.Frame(), o)
}

// Show and ShowInitial show the unchanged Party Land PF1 and PF2 frames.
func Show(frame *image.RGBA, duration time.Duration) error {
	return desktop.ShowFrame(frame, duration, "Pinball Fantasies — Party Land — PF1")
}

func ShowInitial(frame *image.RGBA, duration time.Duration) error {
	return desktop.ShowFrame(frame, duration, "Pinball Fantasies — Party Land — PF2")
}

// ShowPhysics keeps one deterministic original sync per presentation step.
func ShowPhysics(first *image.RGBA, duration time.Duration, next func(PhysicsControls) (*image.RGBA, error)) error {
	return ShowTablePhysics(first, duration, "Party Land", next)
}

func ShowTablePhysics(first *image.RGBA, duration time.Duration, table string, next func(PhysicsControls) (*image.RGBA, error)) error {
	return desktop.ShowSteps(first, duration, "Pinball Fantasies — "+table+" (Down spring; Space push; Shift/Ctrl/Alt flippers)", next)
}
