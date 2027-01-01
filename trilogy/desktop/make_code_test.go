//go:build linux || windows

package desktop

import "testing"

func TestMakeCode(t *testing.T) {
	defer func() { TabKey, SideArrows, ModifierKeys = 0, false, false }()
	optional := []int{keyTab, keyLeftArrow, keyRightArrow, keyCapsLock, keyLeftShift, keyRightShift, keyCtrl}
	for _, key := range optional {
		if got := makeCode(key); got != 127 {
			t.Errorf("%#x: %d by default", key, got)
		}
	}
	TabKey, SideArrows, ModifierKeys = keyTab, true, true
	for _, key := range append(optional, 28, 72) {
		if got := makeCode(key); int(got) != key {
			t.Errorf("%#x: %#x when wanted", key, got)
		}
	}
}

// The Windows messages of the modifiers carry their own make codes, on either
// side, and still hold the flippers.
func TestWindowsModifierCodes(t *testing.T) {
	for _, tc := range []struct {
		name      string
		vk        uint32
		l         uintptr
		key, held int
	}{
		{"Caps Lock", 0x14, 0x3A << 16, keyCapsLock, 0},
		{"left Shift", 0x10, 0x2A << 16, keyLeftShift, 1},
		{"right Shift", 0x10, 0x36 << 16, keyRightShift, 2},
		{"left Ctrl", 0x11, 0x1D << 16, keyCtrl, 1},
		{"right Ctrl", 0x11, 0x1D<<16 | 1<<24, keyCtrl, 2},
		{"left Alt", 0x12, 0x38 << 16, 127, 1},
	} {
		k := windowsKeys{}
		e := k.key(tc.vk, tc.l, true)
		if len(e) != 1 || e[0].kind != 2 || e[0].key != tc.key || k.held() != tc.held {
			t.Errorf("%s: %+v, holds %d", tc.name, e, k.held())
		}
	}
}
