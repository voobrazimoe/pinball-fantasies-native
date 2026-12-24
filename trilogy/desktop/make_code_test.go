//go:build linux || windows

package desktop

import "testing"

func TestMakeCode(t *testing.T) {
	defer func() { TabKey, SideArrows = 0, false }()
	for _, key := range []int{keyTab, keyLeftArrow, keyRightArrow} {
		if got := makeCode(key); got != 127 {
			t.Errorf("%#x: %d by default", key, got)
		}
	}
	TabKey, SideArrows = keyTab, true
	for _, key := range []int{keyTab, keyLeftArrow, keyRightArrow, 28, 72} {
		if got := makeCode(key); int(got) != key {
			t.Errorf("%#x: %#x when wanted", key, got)
		}
	}
}
