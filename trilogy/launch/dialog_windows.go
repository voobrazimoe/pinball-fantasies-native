//go:build windows

package launch

import (
	"runtime"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
)

func up(name string) *syscall.LazyProc { return user32.NewProc(name) }
func utf(s string) *uint16             { p, _ := syscall.UTF16PtrFromString(s); return p }

type browseInfo struct {
	Owner, Root        uintptr
	DisplayName, Title *uint16
	Flags              uint32
	Callback, Param    uintptr
	Image              int32
}

// A thread-local CBT hook renames the standard buttons as the dialog
// activates, so the plain MessageBox offers the launch choices.
var (
	launchHook    uintptr
	launchButtons map[uintptr]string
)
var launchHookCallback = syscall.NewCallback(func(code, wParam, lParam uintptr) uintptr {
	if int32(code) == 5 { // HCBT_ACTIVATE
		for id, text := range launchButtons {
			up("SetDlgItemTextW").Call(wParam, id, uintptr(unsafe.Pointer(utf(text))))
		}
		up("UnhookWindowsHookEx").Call(launchHook)
		launchHook = 0
	}
	r, _, _ := up("CallNextHookEx").Call(0, code, wParam, lParam)
	return r
})

func ask(g Game) Choice {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// MB_YESNOCANCEL with a demo (Yes, No, Cancel), else MB_OKCANCEL (OK, Cancel)
	style := uintptr(0x1)
	launchButtons = map[uintptr]string{1: "Import…", 2: "Quit"}
	if g.Demo != nil {
		style = 0x3
		launchButtons = map[uintptr]string{6: "Import…", 7: "Play demo", 2: "Quit"}
	}
	thread, _, _ := kernel32.NewProc("GetCurrentThreadId").Call()
	launchHook, _, _ = up("SetWindowsHookExW").Call(5, launchHookCallback, 0, thread) // WH_CBT
	// MB_ICONINFORMATION | MB_SETFOREGROUND
	r, _, _ := up("MessageBoxW").Call(0, uintptr(unsafe.Pointer(utf(g.Text))), uintptr(unsafe.Pointer(utf(g.Title))), style|0x40|0x10000)
	if launchHook != 0 {
		up("UnhookWindowsHookEx").Call(launchHook)
		launchHook = 0
	}
	switch r {
	case 1, 6:
		return ChoiceImport
	case 7:
		return ChoiceDemo
	}
	return ChoiceQuit
}

func pickFolder(g Game) (string, bool) { return pick(g.PickTitle, g.Has != nil) }

func pickPath(title string) (string, error) {
	path, _ := pick(title, true)
	return path, nil
}

func pick(title string, files bool) (string, bool) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// COINIT_APARTMENTTHREADED, required by the resizable folder dialog.
	if r, _, _ := ole32.NewProc("CoInitializeEx").Call(0, 2); r == 0 || r == 1 {
		defer ole32.NewProc("CoUninitialize").Call()
	}
	name := make([]uint16, 260)
	info := browseInfo{DisplayName: &name[0], Title: utf(title), Owner: ownWindow(),
		Flags: 0x1 | 0x40 | 0x200} // BIF_RETURNONLYFSDIRS | BIF_NEWDIALOGSTYLE | BIF_NONEWFOLDERBUTTON
	if files {
		info.Flags |= 0x4000 // BIF_BROWSEINCLUDEFILES: an installer or a CD image
	}
	list, _, _ := shell32.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&info)))
	if list == 0 {
		return "", false
	}
	defer ole32.NewProc("CoTaskMemFree").Call(list)
	path := make([]uint16, 32768)
	if r, _, _ := shell32.NewProc("SHGetPathFromIDListEx").Call(list, uintptr(unsafe.Pointer(&path[0])), uintptr(len(path)), 0); r == 0 {
		return "", false
	}
	return syscall.UTF16ToString(path), true
}

// ownWindow is the program's window when it is in front, so that the chooser
// stays above it, also in fullscreen; 0 before there is one.
func ownWindow() uintptr {
	window, _, _ := up("GetForegroundWindow").Call()
	var process uint32
	up("GetWindowThreadProcessId").Call(window, uintptr(unsafe.Pointer(&process)))
	if current, _, _ := kernel32.NewProc("GetCurrentProcessId").Call(); uint32(current) != process {
		return 0
	}
	return window
}

func showMessage(g Game, text string) {
	up("MessageBoxW").Call(0, uintptr(unsafe.Pointer(utf(text))), uintptr(unsafe.Pointer(utf(g.Title))), 0x30|0x10000)
}
