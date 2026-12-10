// Package storage finds where a trilogy game keeps what it writes (settings,
// high scores, imported game files): "userdata" beside the executable when
// that folder is writable (portable), else the user's configuration folder;
// under RecompLauncher the folder the launcher names. The original game
// files are only read: CheckSeparate refuses a state folder that is the
// game folder.
package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// LauncherVariable is how RecompLauncher passes the one folder a game it
// starts may write in. It wins over userdata beside the executable, which
// the launcher replaces on every update.
const LauncherVariable = "RECOMPLAUNCHER_DATA"

// Launched reports whether RecompLauncher started the game.
func Launched() bool { return os.Getenv(LauncherVariable) != "" }

// App names a game's folder in the user's configuration folder.
type App struct {
	Folder        string // on Linux and macOS, e.g. "pinballfantasies"
	WindowsFolder string // on Windows, e.g. "PinballFantasies"
}

// Resolve the outer executable, not CWD or an AppImage's temporary mount.
func portableRoot(executable, appImage string, linux bool) (string, error) {
	if linux && appImage != "" {
		executable = appImage
	}
	p, err := filepath.Abs(executable)
	if err != nil {
		return "", err
	}
	p, err = filepath.EvalSymlinks(p)
	if err != nil {
		return "", fmt.Errorf("portable executable path: %w", err)
	}
	return filepath.Dir(p), nil
}

// PortableRoot is the folder of the executable (of the AppImage on Linux).
func PortableRoot() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	// The packaged Linux AppRun starts the game either through its bundled
	// loader or directly on the host libraries; it names the bundled loader so
	// both launches share one portable folder.
	if loader := os.Getenv("PF_PORTABLE_EXECUTABLE"); runtime.GOOS == "linux" && loader != "" {
		exe = loader
	}
	return portableRoot(exe, os.Getenv("APPIMAGE"), runtime.GOOS == "linux")
}

// Writable creates dir if needed, checks a file can be written there and
// returns its resolved path.
func Writable(dir string) (string, error) {
	p, err := filepath.Abs(dir)
	if err == nil {
		err = os.MkdirAll(p, 0700)
	}
	if err == nil {
		var f *os.File
		f, err = os.CreateTemp(p, ".native-write-check-*")
		if err == nil {
			_, err = f.Write([]byte("portable storage check\n"))
			ce := f.Close()
			re := os.Remove(f.Name())
			if err == nil {
				err = ce
			}
			if err == nil {
				err = re
			}
		}
	}
	if err != nil {
		return "", fmt.Errorf("cannot write native state in %q: %w; move the game to a writable directory or use -config-dir and -high-score-dir", dir, err)
	}
	return filepath.EvalSymlinks(p)
}

// UserDir is the game's writable folder: the launcher's, else userdata
// beside the executable, else the user's configuration folder.
func (a App) UserDir() (string, error) {
	if dir := os.Getenv(LauncherVariable); dir != "" {
		return Writable(dir)
	}
	root, err := PortableRoot()
	if err != nil {
		return "", err
	}
	return a.Portable(root, os.UserConfigDir)
}

// Portable is userdata under root when writable, else the app's folder in
// userConfig.
func (a App) Portable(root string, userConfig func() (string, error)) (string, error) {
	dir, portableErr := Writable(filepath.Join(root, "userdata"))
	if portableErr == nil {
		return dir, nil
	}
	base, err := userConfig()
	if err != nil {
		return "", fmt.Errorf("%v; user configuration fallback: %w", portableErr, err)
	}
	name := a.Folder
	if runtime.GOOS == "windows" {
		name = a.WindowsFolder
	}
	dir, err = Writable(filepath.Join(base, name))
	if err != nil {
		return "", fmt.Errorf("%v; user configuration fallback: %w", portableErr, err)
	}
	return dir, nil
}

// StateDirectory is override (checked writable) or UserDir.
func (a App) StateDirectory(override string) (string, error) {
	if override != "" {
		return Writable(override)
	}
	return a.UserDir()
}

// CheckSeparate refuses a state folder that is the original data folder, so
// the game's own files are never overwritten.
func CheckSeparate(dataDir, stateDir string) error {
	data, err := filepath.EvalSymlinks(dataDir)
	if err != nil {
		return err
	}
	state, err := filepath.EvalSymlinks(stateDir)
	if err != nil {
		return err
	}
	same := data == state
	if runtime.GOOS == "windows" {
		same = strings.EqualFold(data, state)
	}
	if same {
		return fmt.Errorf("native state directory must differ from original data directory %q; use userdata or another -config-dir/-high-score-dir", dataDir)
	}
	return nil
}
