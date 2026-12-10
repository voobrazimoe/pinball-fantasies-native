package overlay

import (
	"image"
	"testing"
)

func TestNoticeLastsItsTime(t *testing.T) {
	frame := image.NewRGBA(image.Rect(0, 0, 320, 200))
	var n Notice
	var buf *image.RGBA
	n.Show("CRT LOTTES", 100)
	out := n.Over(&buf, frame, 200)
	if out == frame {
		t.Fatal("notice not drawn")
	}
	lit := 0
	for i := 0; i < len(out.Pix); i += 4 {
		if out.Pix[i] == 0xFF {
			lit++
		}
	}
	if lit < 50 {
		t.Fatalf("%d pixels lit", lit)
	}
	for _, b := range frame.Pix {
		if b != 0 {
			t.Fatal("the game's frame was drawn on")
		}
	}
	if n.Over(&buf, frame, 100+NoticeTime) != frame {
		t.Fatal("notice shown after its time")
	}
	for r, g := range glyphs {
		for _, row := range g {
			if len(row) != 5 {
				t.Fatalf("glyph %q row %q", r, row)
			}
		}
	}
}
