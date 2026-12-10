package platform

import (
	"path/filepath"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/storage"
)

func DefaultDataDir() string { return "" }

// The folders are the shared trilogy storage; Fantasies names its own.
var app = storage.App{Folder: "pinballfantasies", WindowsFolder: "PinballFantasies"}

const launcherDataVariable = storage.LauncherVariable

func launched() bool { return storage.Launched() }

func PortableRoot() (string, error) { return storage.PortableRoot() }

func ResolveDataDir(value string) (string, error) {
	if value != "" {
		return filepath.Abs(value)
	}
	return PortableRoot()
}

func writableDirectory(dir string) (string, error) { return storage.Writable(dir) }

func UserStorageDir() (string, error) { return app.UserDir() }

func portableStorage(root string, userConfig func() (string, error)) (string, error) {
	return app.Portable(root, userConfig)
}

// Explicit overrides are checked too, before gameplay can mutate state.
func StateDirectory(override string) (string, error) { return app.StateDirectory(override) }

// Supplied legacy CFG/HI names also name native writable files. Reject aliases
// of the data root so an explicit override cannot overwrite the originals.
func CheckStateSeparate(dataDir, stateDir string) error {
	return storage.CheckSeparate(dataDir, stateDir)
}
