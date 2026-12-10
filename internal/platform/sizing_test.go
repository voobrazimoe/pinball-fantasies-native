//go:build linux || windows

package platform

import (
	"image"
	"testing"
)

func TestSelectorScanlineAspect(t *testing.T) {
	if logicalSize(image.Pt(640, 240)) != image.Pt(640, 480) {
		t.Fatal("selector scanline aspect")
	}
	for _, h := range []int{240, 350, 609} {
		if logicalSize(image.Pt(320, h)) != image.Pt(320, h) {
			t.Fatal(h)
		}
	}
}
