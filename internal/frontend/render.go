package frontend

import (
	"image"
	"image/color"
	"image/draw"
	"pinballfantasies/internal/assets"
	"pinballfantasies/internal/presentation"
	"pinballfantasies/internal/settings"
)

type View struct {
	SpeedMatrix    *presentation.Display
	GameshowMatrix *presentation.Display
	StonesMatrix   *presentation.Display
	Art            *assets.FrontendArt
	Font5, Font13  []byte
	Matrix         *presentation.Display
	// Reuse lets table frames be composed into one retained buffer. The
	// frame is then only valid until the next one is requested.
	Reuse   bool
	scratch *image.RGBA
}

func NewView(a *assets.FrontendArt, table []byte) *View {
	return &View{Art: a, Font5: table[0x20450 : 0x20450+36*5], Font13: table[0x1ff40 : 0x1ff40+42*13], Matrix: presentation.New(1, table)}
}

func (v *View) Frame(m *Model) *image.RGBA { return v.framePresentation(m, false) }

func (v *View) framePresentation(m *Model, full bool) *image.RGBA {
	c := m.Settings
	if full {
		c.ScrollMode = settings.ScrollOff
	}
	switch m.Mode {
	case Startup:
		return v.startup(m)
	case Options:
		return v.optionsFrame(m, full)
	case Selector, SelectorText:
		return v.selectorFrame(m)
	case Quit:
		return black(640, 240)
	case Closing:
		return v.closingFrame(m)
	}
	// The table owns these frames whole; compose them exactly once.
	switch m.Mode {
	case Playing:
		return v.sessionFrame(m)
	case GameEnd, Initials, EntryWait:
		if m.sourceScoreStage != 0 {
			return v.sessionFrame(m)
		}
	}
	out := v.tableFrame(m)
	draw.Draw(out, image.Rect(0, c.MatrixY(), 320, c.MatrixY()+33), image.NewUniform(color.RGBA{0, 0, 0, 255}), image.Point{}, draw.Src)
	switch m.Mode {
	case GameEnd:
		// end_gamen's six-sync handoff clears the display before score entry.
	case Paused:
		v.matrixText(out, "GAME PAUSED", 72, 2, m.Selected, c.MatrixY())
	case QuitQuestion:
		v.matrixText(out, "REALLY QUIT (Y OR N)", 0, 2, m.Selected, c.MatrixY())
	case Initials, EntryWait:
		v.matrixText(out, m.entryText(), 0, 2, m.Selected, c.MatrixY())
	case TableAttract:
		t := v.tableMatrix(m.Selected)
		t.drawAt(out, m.attractMatrix(t.display), c.MatrixY())
	}
	return out
}

// tableFrame is the table without the frontend's text on its matrix.
func (v *View) tableFrame(m *Model) *image.RGBA {
	if m.Mode == TableAttract {
		if s, ok := m.Session.(attractRenderer); ok {
			if out := s.AttractFrame(m.Counter); out != nil {
				return out
			}
		}
	}
	return v.sessionFrame(m)
}

func (v *View) sessionFrame(m *Model) *image.RGBA {
	if s, ok := m.Session.(frameReuser); ok && v.Reuse {
		v.scratch = s.FrameInto(v.scratch)
		return v.scratch
	}
	return m.Session.Frame()
}

func black(w, h int) *image.RGBA {
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(im, im.Rect, image.NewUniform(color.RGBA{0, 0, 0, 255}), image.Point{}, draw.Src)
	return im
}

func blit(dst *image.RGBA, p *assets.FrontendPicture, x, y, w, h, sx, sy int) {
	draw.Draw(dst, image.Rect(x, y, x+w, y+h), p.Frame(), image.Pt(sx, sy), draw.Src)
}
