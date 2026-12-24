// Package port is Pinball Fantasies for a program that plays more than one
// game of the trilogy: finding and importing the original files, and the
// running game as a hostabi.Core. The single game's apps do not use it.
package port

import (
	"image"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"

	"pinballfantasies/internal/demodata"
	"pinballfantasies/internal/engine"
	"pinballfantasies/internal/frontend"
	"pinballfantasies/internal/install"
)

// Edition is the only edition's name in Found and as a folder.
const Edition = "Data"

// Found names the edition whose files lie in the last folder of trail, or "".
func Found(trail []string) string {
	if frontend.HasFullGame(trail[len(trail)-1]) {
		return Edition
	}
	return ""
}

// Copy imports the edition that Found named into the empty folder stage.
func Copy(trail []string, stage string) error {
	return install.Copy(trail[len(trail)-1], stage)
}

// Check says what keeps an imported folder from being played.
func Check(dir string) error { return install.Check(dir) }

// Ready is a quick Check, for each start.
func Ready(dir string) bool { return frontend.HasFullGame(dir) }

// Demo unpacks the bundled 10-minute demo; cleanup removes it.
func Demo() (dir string, cleanup func(), err error) { return demodata.Extract() }

// Load starts the game in data on host clock ns and keeps what it writes in
// state.
func Load(data, state string, ns int64) (hostabi.Core, error) {
	e, err := engine.Load(data, state, ns)
	if err != nil {
		return nil, err
	}
	return engine.Core{Engine: e}, nil
}

// Shape is the size, in square pixels, that a frame is shown in: the 640x240
// screens have doubled lines.
func Shape(frame image.Point) image.Point {
	if frame == image.Pt(640, 240) {
		return image.Pt(640, 480)
	}
	return frame
}

// Explain says what a folder without the game lacks.
func Explain(dir string) error { return install.Check(dir) }
