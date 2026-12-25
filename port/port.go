// Package port is Pinball Fantasies for a program that plays more than one
// game of the trilogy: finding and importing the original files, and the
// running game as a hostabi.Core. The single game's apps do not use it.
package port

import (
	"image"
	"os"
	"path/filepath"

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

// Logo is the title picture of the game in data, with the places of the
// game's name and of plain ground in it. The picture fills a 4:3 screen.
func Logo(data string) (picture *image.RGBA, logo, ground image.Rectangle, err error) {
	picture, err = frontend.TitlePicture(data)
	return picture, image.Rect(50, 140, 540, 336), image.Rect(0, 0, 40, 40), err
}

// Suspended tells whether the last program with state was ended by the system
// during a game, which the next Load then restores. The demo and the full game
// share the place.
func Suspended(state, _ string) bool {
	_, err := os.Stat(filepath.Join(state, engine.SnapshotName))
	return err == nil
}
