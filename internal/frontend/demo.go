package frontend

import (
	"errors"
	"io/fs"
	"pinballfantasies/internal/dosname"

	"pinballfantasies/internal/assets"
	"pinballfantasies/internal/audio"
	"pinballfantasies/internal/datalayout"
	"pinballfantasies/internal/partyland"
	"pinballfantasies/internal/physics"
	"pinballfantasies/internal/settings"
)

// DemoNamesRequired is the official 10-minute demo's runtime fingerprint.
// Launcher, drivers, TIMER.BIN and settings files are not runtime roles.
var DemoNamesRequired = []string{"INTRO.PRG", "INTRO.MOD", "MOD2.MOD", "TABLE1.PRG", "TABLE1.MOD"}

// DemoProfileID marks a runtime loaded from the official 10-minute demo.
const DemoProfileID = datalayout.PartyLandDemoProfile

// loadDemo runs the demo's own INTRO: startup, selector with its NOT
// AVAILABLE advertising cards, text pages and options. Party Land is the only
// table; TABLE2-4 have no factory. High scores are volatile factory values.
func loadDemo(dataDir string, configStore *settings.Store) (*Runtime, error) {
	files, err := readFiles(dataDir, DemoNamesRequired)
	if err != nil {
		return nil, err
	}
	id, err := datalayout.DetectDemoInstallation(files["INTRO.PRG"], files["TABLE1.PRG"])
	if err != nil {
		return nil, err
	}
	records, err := datalayout.DemoRecords(files["TABLE1.PRG"])
	if err != nil {
		return nil, err
	}
	if err := files.prepare(id); err != nil {
		return nil, err
	}
	art, err := assets.DecodeFrontend(files["INTRO.PRG"])
	if err != nil {
		return nil, err
	}
	data := files["TABLE1.PRG"]
	table, err := physics.DecodePartyLand(data)
	if err != nil {
		return nil, err
	}
	module, err := files.module("TABLE1.MOD", audio.Decode)
	if err != nil {
		return nil, err
	}
	intro, menu, err := files.frontendMusic()
	if err != nil {
		return nil, err
	}
	config, err := loadSettings(dataDir, configStore)
	if err != nil {
		return nil, err
	}
	scores, err := files.factoryScores()
	if err != nil {
		return nil, err
	}
	// No HI load/save is proved for the demo: scores live for this run only.
	model, err := newWithDefaults(nil, nil, scores)
	if err != nil {
		return nil, err
	}
	model.Factories[0] = model.newTableFactory(module, func() loadedTable {
		// Every table entry is a fresh table lifetime: timer 0, not expired.
		return partyland.NewDemo(table, data, partyland.DemoInputs{PlayersText: records.PlayersText, ExpiryTexts: records.ExpiryTexts})
	})
	model.Demo = true
	model.ClosingText, err = datalayout.DemoClosingMessage()
	if err != nil {
		return nil, err
	}
	model.Settings = config
	model.SettingsStore = configStore
	return &Runtime{ProfileID: id, Model: model, View: NewView(art, data), Intro: intro, Menu: menu, Player: audio.New(intro)}, nil
}

// A folder without any of TABLE2-4.PRG is offered to the demo detector; a
// partial full installation keeps its ordinary missing-file error.
func missingFullInstallation(err error) bool { return errors.Is(err, fs.ErrNotExist) }
func demoFolder(dataDir string) bool {
	for _, name := range []string{"TABLE2.PRG", "TABLE3.PRG", "TABLE4.PRG"} {
		if _, err := dosname.Stat(dataDir, name); !errors.Is(err, fs.ErrNotExist) {
			return false
		}
	}
	return true
}
