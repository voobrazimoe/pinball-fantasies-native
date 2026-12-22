package frontend

import (
	"fmt"
	"pinballfantasies/internal/assets"
	"pinballfantasies/internal/audio"
	"pinballfantasies/internal/datalayout"
	"pinballfantasies/internal/dosname"
	"pinballfantasies/internal/gameshow"
	"pinballfantasies/internal/partyland"
	"pinballfantasies/internal/physics"
	"pinballfantasies/internal/presentation"
	"pinballfantasies/internal/settings"
	"pinballfantasies/internal/speeddevils"
	"pinballfantasies/internal/stones"
	"pinballfantasies/internal/tablelogic"
	"strings"
)

var runtimeNamesRequired = []string{"INTRO.PRG", "INTRO.MOD", "MOD2.MOD", "TABLE1.PRG", "TABLE1.MOD", "TABLE2.PRG", "TABLE2.MOD", "TABLE3.PRG", "TABLE3.MOD", "TABLE4.PRG", "TABLE4.MOD"}

// FullNamesRequired lists the files a full four-table installation supplies.
func FullNamesRequired() []string { return append([]string(nil), runtimeNamesRequired...) }

func Load(dataDir string, store Store) (*Runtime, error) {
	// Library callers get installation compatibility without user-config writes.
	return LoadConfigured(dataDir, store, nil)
}

// HasFullGame tells whether dir holds every file the full game needs. It
// does not open them; Load checks what they contain.
func HasFullGame(dir string) bool {
	for _, name := range FullNamesRequired() {
		if _, err := dosname.Stat(dir, name); err != nil {
			return false
		}
	}
	return true
}

// tablePrograms are the four tables in F1..F4 order.
var tablePrograms = [4]struct {
	decode func([]byte) (*physics.Table, error)
	module func([]byte) (*audio.Module, error)
	fresh  func(*physics.Table, []byte) loadedTable
}{
	{physics.DecodePartyLand, audio.Decode, func(t *physics.Table, prg []byte) loadedTable { return partyland.New(t, prg) }},
	{physics.DecodeSpeedDevils, audio.DecodeSpeedDevils, func(t *physics.Table, prg []byte) loadedTable { return speeddevils.New(t, prg) }},
	{physics.DecodeGameshow, audio.DecodeGameshow, func(t *physics.Table, prg []byte) loadedTable { return gameshow.New(t, prg) }},
	{physics.DecodeStones, audio.DecodeStones, func(t *physics.Table, prg []byte) loadedTable { return stones.New(t, prg) }},
}

// loadedTable is a new table before its first ball.
type loadedTable interface {
	Session
	Configure(settings.Config)
	SetHighScore(tablelogic.Decimal)
	AttachAudio(*audio.Module)
}

// newTableFactory starts each game on a fresh table with the model's current
// settings.
func (m *Model) newTableFactory(module *audio.Module, fresh func() loadedTable) Factory {
	return func(top tablelogic.Decimal) (Session, error) {
		g := fresh()
		g.Configure(m.SessionConfig())
		g.SetHighScore(top)
		g.AttachAudio(module)
		return g, nil
	}
}

func LoadConfigured(dataDir string, store Store, configStore *settings.Store) (*Runtime, error) {
	// Read required inputs before decoding so incomplete installs keep their
	// normal filename error. Adoption and relaunch re-detect the same profile.
	files, err := readFiles(dataDir, runtimeNamesRequired)
	if err != nil {
		if missingFullInstallation(err) && demoFolder(dataDir) {
			return loadDemo(dataDir, configStore)
		}
		return nil, err
	}
	profileID, err := files.detectProfile()
	if err != nil {
		return nil, err
	}
	art, err := assets.DecodeFrontend(files["INTRO.PRG"])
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
	switch s := store.(type) {
	case FileStore:
		store = installationScoreStore{FileStore: s, defaults: scores}
	case *FileStore:
		store = installationScoreStore{FileStore: *s, defaults: scores}
	}
	model, err := newWithDefaults(store, nil, scores)
	if err != nil {
		return nil, err
	}
	model.Settings = config
	model.SettingsStore = configStore
	for i, program := range tablePrograms {
		prg := files[tableFile(i, "PRG")]
		table, err := program.decode(prg)
		if err != nil {
			return nil, err
		}
		module, err := files.module(tableFile(i, "MOD"), program.module)
		if err != nil {
			return nil, err
		}
		model.Factories[i] = model.newTableFactory(module, func() loadedTable { return program.fresh(table, prg) })
	}
	view := NewView(art, files["TABLE1.PRG"])
	view.SpeedMatrix = presentation.New(2, files["TABLE2.PRG"])
	view.GameshowMatrix = presentation.New(3, files["TABLE3.PRG"])
	view.StonesMatrix = presentation.New(4, files["TABLE4.PRG"])
	view.StonesMatrix.UseSourceMatrixOff()
	return &Runtime{ProfileID: profileID, Model: model, View: view, Intro: intro, Menu: menu, Player: audio.New(intro)}, nil
}

// gameFiles are an installation's files by name. The programs are as they
// are on disk until detectProfile maps them to the canonical layout.
type gameFiles map[string][]byte

func tableFile(index int, extension string) string {
	return fmt.Sprintf("TABLE%d.%s", index+1, extension)
}

func readFiles(dataDir string, names []string) (gameFiles, error) {
	files := make(gameFiles)
	for _, name := range names {
		data, err := dosname.ReadFile(dataDir, name)
		if err != nil {
			return nil, err
		}
		files[name] = data
	}
	return files, nil
}

func (f gameFiles) detectProfile() (string, error) {
	programs := make(map[string][]byte)
	for name, data := range f {
		if strings.HasSuffix(name, ".PRG") {
			programs[name] = data
		}
	}
	id, err := datalayout.DetectInstallation(programs)
	if err != nil {
		return "", err
	}
	return id, f.prepare(id)
}

// prepare replaces every program with its canonical layout.
func (f gameFiles) prepare(profileID string) error {
	for _, name := range runtimeNamesRequired {
		data, ok := f[name]
		if !ok || !strings.HasSuffix(name, ".PRG") {
			continue
		}
		prepared, err := datalayout.PreparePRGForProfile(profileID, name, data)
		if err != nil {
			return err
		}
		f[name] = prepared
	}
	return nil
}

func (f gameFiles) module(name string, decode func([]byte) (*audio.Module, error)) (*audio.Module, error) {
	module, err := decode(f[name])
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return module, nil
}

func (f gameFiles) frontendMusic() (intro, menu *audio.Module, err error) {
	if intro, err = f.module("INTRO.MOD", audio.DecodeIntro); err != nil {
		return nil, nil, err
	}
	menu, err = f.module("MOD2.MOD", audio.DecodeMenu)
	return intro, menu, err
}

// factoryScores are the default high scores with the initials stored in each
// table program present.
func (f gameFiles) factoryScores() (scores [4]Scores, err error) {
	for i := range scores {
		scores[i] = Defaults(i + 1)
		name := tableFile(i, "PRG")
		program, ok := f[name]
		if !ok {
			continue // the demo has only Party Land
		}
		initials, err := datalayout.FactoryInitials(name, program)
		if err != nil {
			return scores, err
		}
		for rank := range scores[i] {
			scores[i][rank].Name = initials[rank]
		}
	}
	return scores, nil
}

func loadSettings(dataDir string, store *settings.Store) (settings.Config, error) {
	if store == nil {
		store = &settings.Store{Directory: dataDir}
	}
	return store.Load()
}
