//go:build linux || windows

package platform

import (
	"fmt"
	"os"
	"path/filepath"

	"pinballfantasies/internal/demodata"
	"pinballfantasies/internal/dosname"
	"pinballfantasies/internal/frontend"
	"pinballfantasies/internal/install"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/launch"
)

// ErrQuit reports that the player closed the launch choice.
var ErrQuit = launch.ErrQuit

type launchChoice = launch.Choice

const (
	launchImport = launch.ChoiceImport
	launchDemo   = launch.ChoiceDemo
	launchQuit   = launch.ChoiceQuit
)

// game is Fantasies' import in the shared launch dialog.
var game = launch.Game{
	Title:     "Pinball Fantasies",
	Text:      launchText,
	PickTitle: "Choose the Pinball Fantasies folder, a GOG installation or the GOG installer",
	Demo:      demodata.Extract,
	Has:       frontend.HasFullGame,
	Copy:      install.Copy,
	Validate:  install.Check,
}

// ChooseDataDir finds the game data for the interactive frontend. An explicit
// directory, a personal bundle, a game beside the executable or a previously
// imported game start directly. Otherwise the player either imports the full
// game into native storage or plays the bundled 10-minute demo.
func ChooseDataDir(value string) (string, func(), error) {
	if value != "" && len(personalPayload) == 0 && packed(value) {
		return importPacked(value)
	}
	if value != "" || len(personalPayload) != 0 {
		return PrepareDataDir(value)
	}
	if root, err := PortableRoot(); err == nil {
		if _, err := dosname.Stat(root, "INTRO.PRG"); err == nil {
			return root, func() {}, nil
		}
	}
	storage, err := UserStorageDir()
	if err != nil {
		return "", nil, err
	}
	imported := filepath.Join(storage, "Data")
	// The import was validated as a whole; startup only checks it is still there.
	if frontend.HasFullGame(imported) {
		return imported, func() {}, nil
	}
	return launch.Choose(game, imported)
}

func chooseLaunch(imported string, ask func() launchChoice, pick func() (string, bool), show func(string)) (string, func(), error) {
	return launch.ChooseWith(game, imported, ask, pick, show)
}

// packed tells whether an explicit choice exists but holds no loose game
// files: a GOG installation, an installer, a CD image or a folder above.
func packed(value string) bool {
	if _, err := os.Stat(value); err != nil {
		return false
	}
	_, err := dosname.Stat(value, "INTRO.PRG")
	return err != nil
}

// importPacked imports an explicit choice once; later starts reuse it.
func importPacked(value string) (string, func(), error) {
	storage, err := UserStorageDir()
	if err != nil {
		return "", nil, err
	}
	imported := filepath.Join(storage, "Data")
	if !frontend.HasFullGame(imported) {
		if err := launch.Import(game, value, imported); err != nil {
			return "", nil, fmt.Errorf("%s: %w", value, err)
		}
	}
	return imported, func() {}, nil
}

// SDL message boxes do not wrap, so the text carries its own line breaks.
const launchText = "Pinball Fantasies needs the original DOS game files.\n\n" +
	"Import the full game from its folder, a GOG installation or the GOG\n" +
	"installer (choose the file or the folder it is in),\n" +
	"or play the official 10-minute Party Land demo that comes with this build."
