package frontend

import (
	"image"
	"strings"
)

func (m *Model) closingKey(k Key) {
	if k == Escape {
		m.Mode = Quit
		m.End = ProgramQuit
	}
}

// closingFrame is the launcher's DOS text screen (80x25 cells, 640x400),
// drawn with the INTRO font at half width so 69-column rows fit.
func (v *View) closingFrame(m *Model) *image.RGBA {
	out := black(640, 400)
	for i, line := range m.ClosingText {
		line = strings.ToUpper(line)
		full := black(18*len(line)+24, 14)
		v.selectorTextFont(full, v.Art.Font, line, 0, 0, 63)
		for y := 0; y < 14; y++ {
			for x := 0; 2*x+1 < full.Rect.Dx() && 8+x < 640; x++ {
				a, b := full.RGBAAt(2*x, y), full.RGBAAt(2*x+1, y)
				if int(b.R)+int(b.G)+int(b.B) > int(a.R)+int(a.G)+int(a.B) {
					a = b
				}
				out.SetRGBA(8+x, 16+i*16+y, a)
			}
		}
	}
	return out
}
