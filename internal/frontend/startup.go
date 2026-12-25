package frontend

import (
	"image"
	"image/color"
	"image/draw"
	"pinballfantasies/internal/assets"
)

// INTRO wait_music uses a 50 Hz music counter; palette fades use synca.
type startupPart struct{ picture, frames, until, from, to int }

var startupParts = []startupPart{
	{0, 0, 1, 0, 0}, {0, 20, 0, 0, 63}, {0, 0, 302, 63, 63}, {0, 20, 0, 63, 0},
	{1, 10, 0, 127, 63}, {1, 0, 620, 63, 63}, {1, 20, 0, 63, 0},
	{2, 10, 0, 127, 63}, {2, 0, 891, 63, 63}, {2, 20, 0, 63, 0},
	{3, 8, 0, 0, 63}, {3, 0, 0, 63, 63}, {3, 20, 0, 63, 0},
	{4, 20, 0, 0, 63}, {4, 0, 1500, 63, 63}, {4, 20, 0, 63, 0},
}

// restartIntro is a fresh INTRO process after the demo's QUIT.
func (m *Model) restartIntro() {
	m.End = Completed
	m.Session, m.sessionSynced = nil, false
	m.Mode, m.Counter = Startup, 540
	m.Segment, m.SegmentTick, m.IntroClock = 0, 0, 0
	m.Page, m.PreviousPage, m.TextPage, m.Reveal, m.SidebarTick = 0, 0, 0, 0, 0
}

func (m *Model) startupKey(k Key) {
	if k == Space {
		m.selector()
	}
}

func (m *Model) advanceStartup() {
	m.SegmentTick++
	p := startupParts[m.Segment]
	if (p.frames > 0 && m.SegmentTick >= p.frames) || (p.frames == 0 && m.IntroClock*50/60 > uint64(p.until)) {
		m.Segment++
		m.SegmentTick = 0
		if m.Segment == len(startupParts) {
			m.selector()
		}
	}
}

func (v *View) startup(m *Model) *image.RGBA {
	p := startupParts[m.Segment]
	w, h := 320, 240
	if p.picture == 4 {
		w, h = 640, 480
	}
	out := black(w, h)
	a := v.Art.Startup
	switch p.picture {
	case 0:
		blit(out, a[0], 0, 0, 320, 240, 0, 0)
		blit(out, a[1], 0, v.Art.StartupLowerY, 320, 240-v.Art.StartupLowerY, 0, 0)
	case 1:
		// INTRO loads Viking at row240, but sets CRTC start to row247.
		// The second IFF is 130 rows, starting at buffer row365.
		blit(out, a[3], 0, -7, 320, 126, 0, 0)
		blit(out, a[2], 0, 118, 320, 130, 0, 0)
	case 2:
		blit(out, a[4], 0, 0, 320, 110, 0, 0)
		blit(out, a[5], 0, 110, 320, 130, 0, 0)
	case 3:
		blit(out, a[6], 0, 0, 320, 200, 0, 0)
	case 4:
		out = titlePicture(v.Art)
	}
	fade := p
	phase := m.SegmentTick
	if fade.frames == 0 {
		for i := m.Segment - 1; i >= 0; i-- {
			q := startupParts[i]
			if q.picture == p.picture && q.frames > 0 {
				fade = q
				phase = q.frames - 1
				break
			}
		}
	}
	endpoint := func(level, value int) int {
		switch level {
		case 0:
			return 0
		case 127:
			return 63
		default:
			return value
		}
	}
	for i := 0; i < len(out.Pix); i += 4 {
		for c := 0; c < 3; c++ {
			value := int(out.Pix[i+c] >> 2)
			if fade.frames > 0 {
				if phase >= fade.frames {
					phase = fade.frames - 1
				}
				old, new := endpoint(fade.from, value), endpoint(fade.to, value)
				value = (old*(fade.frames-phase) + new*phase) / fade.frames
			} else {
				value = endpoint(p.to, value)
			}
			out.Pix[i+c] = assets.DACRGB(byte(value))
		}
	}
	return out
}

// titlePicture is the last picture of the startup, 640x480.
func titlePicture(art *assets.FrontendArt) *image.RGBA {
	out, title := black(640, 480), art.Startup[7]
	// BIOS mode12h clears VRAM to index0, then INTRO fades the image's
	// entire DAC palette. Unwritten pixels therefore use its color0 too.
	pal := title.Palette
	draw.Draw(out, out.Rect, image.NewUniform(color.RGBA{pal[0], pal[1], pal[2], 255}), image.Point{}, draw.Src)
	blit(out, title, 0, 150, 640, 178, 0, 0)
	return out
}

// TitlePicture reads the title picture of the full game in dataDir.
func TitlePicture(dataDir string) (*image.RGBA, error) {
	files, err := readFiles(dataDir, runtimeNamesRequired)
	if err != nil {
		return nil, err
	}
	if _, err := files.detectProfile(); err != nil {
		return nil, err
	}
	art, err := assets.DecodeFrontend(files["INTRO.PRG"])
	if err != nil {
		return nil, err
	}
	return titlePicture(art), nil
}
