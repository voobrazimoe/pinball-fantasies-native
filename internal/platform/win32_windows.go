//go:build windows

package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/desktop"
)

// The opt-in input trace goes beside the diagnostics log or into userdata.
func init() {
	desktop.LogDirectory = func() (string, error) {
		if diagnosticFile != nil {
			return filepath.Dir(diagnosticFile.Name()), nil
		}
		dir, err := StateDirectory("")
		if err == nil {
			err = os.MkdirAll(dir, 0700)
		}
		return dir, err
	}
}

// The launcher dialogs and fatal message boxes call a few Win32 functions;
// the game window itself is the shared trilogy desktop host.
var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
)

func up(name string) *syscall.LazyProc { return user32.NewProc(name) }

func utf(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

func apiError(name string, e error) error { return fmt.Errorf("Win32 %s: %w", name, e) }
