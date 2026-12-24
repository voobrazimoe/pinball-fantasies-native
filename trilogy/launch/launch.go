//go:build linux || windows

// Package launch is the first start of a trilogy game without its files:
// a dialog offers to import the original game (validated, then copied into
// the game's own storage, the source left as it is), a bundled demo when
// the game has one, or to quit.
package launch

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/original"
)

// ErrQuit reports that the player closed the launch choice.
var ErrQuit = errors.New("quit")

// ErrNoChooser reports a desktop without a folder chooser (Linux).
var ErrNoChooser = errors.New("no folder chooser (zenity or kdialog) was found")

// Pick asks for a folder, or on Windows also a file such as an installer. It
// returns "" when the player cancels. It may run on any goroutine.
func Pick(title string) (string, error) { return pickPath(title) }

// Game describes one game's import.
type Game struct {
	Title     string // dialog title, e.g. "Pinball Dreams"
	Text      string // the launch question; SDL boxes do not wrap
	PickTitle string // the folder chooser's title
	// Demo, when set, adds "Play demo" and returns the demo's data folder.
	Demo func() (string, func(), error)
	// Has tells whether a folder holds the game's files. With it, the player
	// may also choose a folder above them, a CD image, a GOG installation or
	// a GOG installer (package original).
	Has func(dir string) bool
	// Copy copies the game's files from source into an empty stage folder.
	Copy func(source, stage string) error
	// Validate accepts only a folder the game loads as the full game.
	Validate func(dir string) error
}

// Choice is the player's answer to the launch question.
type Choice int

const (
	ChoiceImport Choice = iota
	ChoiceDemo
	ChoiceQuit
)

// Choose asks until the player imported the game into imported, picked
// the demo or quit (ErrQuit).
func Choose(g Game, imported string) (string, func(), error) {
	return ChooseWith(g, imported, func() Choice { return ask(g) }, func() (string, bool) { return pickFolder(g) }, func(s string) { showMessage(g, s) })
}

// ChooseWith is Choose with its own question, folder chooser and message
// (tests script them).
func ChooseWith(g Game, imported string, ask func() Choice, pick func() (string, bool), show func(string)) (string, func(), error) {
	for {
		switch ask() {
		case ChoiceDemo:
			if g.Demo != nil {
				return g.Demo()
			}
		case ChoiceImport:
			source, ok := pick()
			if !ok {
				continue
			}
			if err := Import(g, source, imported); err != nil {
				show("These files could not be imported.\n\n" + err.Error())
				continue
			}
			return imported, func() {}, nil
		default:
			return "", nil, ErrQuit
		}
	}
}

// Import finds the game in source, validates it, copies it into a staging
// folder beside destination, validates the copy and only then replaces the previous
// import.
func Import(g Game, source, destination string) error {
	parent := filepath.Dir(destination)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	if g.Has != nil {
		dir, cleanup, err := original.Find(source, parent, g.Has)
		defer cleanup()
		switch {
		case err == nil:
			source = dir
		case !errors.Is(err, original.ErrNotFound):
			return err
		} // else Validate says what is missing
	}
	if err := g.Validate(source); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".import-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err := g.Copy(source, stage); err != nil {
		return err
	}
	if err := g.Validate(stage); err != nil {
		return err
	}
	previous := destination + ".previous"
	os.RemoveAll(previous)
	if err := os.Rename(destination, previous); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Rename(stage, destination); err != nil {
		os.Rename(previous, destination)
		return err
	}
	os.RemoveAll(previous)
	return nil
}
