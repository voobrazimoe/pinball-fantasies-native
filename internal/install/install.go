// Package install checks and copies a full game's original files.
package install

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"pinballfantasies/internal/dosname"
	"pinballfantasies/internal/frontend"
)

// Check accepts only an installation the frontend loads as the full game.
func Check(dir string) error {
	r, err := frontend.Load(dir, frontend.FileStore{Directory: dir})
	if err != nil {
		return err
	}
	if r.ProfileID == frontend.DemoProfileID {
		return fmt.Errorf("this folder holds the 10-minute demo; choose the full game folder with INTRO.PRG and TABLE1-4")
	}
	return nil
}

// Copy copies the required files and the optional settings and high-score
// seeds.
func Copy(source, stage string) error {
	required := frontend.FullNamesRequired()
	names := append(required, "PINBALL.CFG", "TABLE1.HI", "TABLE2.HI", "TABLE3.HI", "TABLE4.HI")
	for i, name := range names {
		b, err := dosname.ReadFile(source, name)
		if errors.Is(err, os.ErrNotExist) && i >= len(required) {
			continue
		}
		if err == nil {
			err = os.WriteFile(filepath.Join(stage, name), b, 0600)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
