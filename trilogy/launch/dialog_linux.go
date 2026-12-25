//go:build linux

package launch

/*
#cgo CFLAGS: -I${SRCDIR}/../../.tools/sdl2/usr/include/SDL2 -I${SRCDIR}/../../.tools/sdl2/usr/include/x86_64-linux-gnu
#cgo LDFLAGS: -l:libSDL2-2.0.so.0
#include <SDL.h>
#include <stdlib.h>
static int trilogy_launch_choice(const char *title, const char *text, int demo) {
 SDL_MessageBoxButtonData buttons[3];
 int n = 0;
 buttons[n++] = (SDL_MessageBoxButtonData){SDL_MESSAGEBOX_BUTTON_ESCAPEKEY_DEFAULT, 2, "Quit"};
 if (demo) buttons[n++] = (SDL_MessageBoxButtonData){0, 1, "Play demo"};
 buttons[n++] = (SDL_MessageBoxButtonData){SDL_MESSAGEBOX_BUTTON_RETURNKEY_DEFAULT, 0, "Import game..."};
 const SDL_MessageBoxData data = {SDL_MESSAGEBOX_INFORMATION, NULL, title, text, n, buttons, NULL};
 int choice = 2;
 if (SDL_ShowMessageBox(&data, &choice) != 0) return -1;
 return choice;
}
static void trilogy_launch_message(const char *title, const char *text) {
 SDL_ShowSimpleMessageBox(SDL_MESSAGEBOX_WARNING, title, text, NULL);
}
*/
import "C"
import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"unsafe"
)

func ask(g Game) Choice {
	title, text := C.CString(g.Title), C.CString(g.Text)
	defer C.free(unsafe.Pointer(title))
	defer C.free(unsafe.Pointer(text))
	demo := C.int(0)
	if g.Demo != nil {
		demo = 1
	}
	switch C.trilogy_launch_choice(title, text, demo) {
	case 0:
		return ChoiceImport
	case 1:
		return ChoiceDemo
	case -1:
		// No display for a dialog: keep the command-line behaviour.
		fmt.Fprintln(os.Stderr, "No original game files: place them beside the program or use -data-dir <folder>.")
	}
	return ChoiceQuit
}

// noChooser is what a Linux desktop without a folder chooser is told.
const noChooser = "No folder chooser (zenity or kdialog) was found.\n\nCopy the original game files next to the AppImage, or start it with -data-dir <folder>."

func pickFolder(g Game) (string, bool) {
	path, err := pickPath(g.PickTitle)
	if err != nil {
		showMessage(g, noChooser)
	}
	return path, path != ""
}

// The desktop's own folder chooser runs as a separate program, so the AppImage
// needs no toolkit of its own.
func pickPath(title string) (string, error) {
	for _, command := range [][]string{
		{"zenity", "--file-selection", "--directory", "--title=" + title},
		{"kdialog", "--getexistingdirectory", os.Getenv("HOME"), "--title", title},
	} {
		if _, err := exec.LookPath(command[0]); err != nil {
			continue
		}
		out, err := exec.Command(command[0], command[1:]...).Output()
		if err != nil {
			return "", nil // cancelled
		}
		return strings.TrimRight(string(out), "\n"), nil
	}
	return "", ErrNoChooser
}

func showMessage(g Game, text string) {
	title, c := C.CString(g.Title), C.CString(text)
	defer C.free(unsafe.Pointer(title))
	defer C.free(unsafe.Pointer(c))
	C.trilogy_launch_message(title, c)
}
