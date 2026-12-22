package frontend

import (
	"image"
	"image/color"
	"image/draw"
)

func (m *Model) selector() {
	m.Mode = Selector
	m.Counter = 540
	m.Session = nil
	m.Reveal = 0
	m.SidebarTick = 0
}

func (m *Model) selectorKey(k Key) error {
	switch {
	case k == Escape:
		m.leaveSelector()
	case k == F5:
		m.openOptions()
	case k >= F1 && k <= F4:
		return m.chooseTable(k)
	case k == Space || k == Enter:
		m.advanceSelector(k == Enter)
	}
	return nil
}

// leaveSelector ends INTRO, from the pictures and from the text pages.
func (m *Model) leaveSelector() {
	m.saveSettings()
	if len(m.ClosingText) > 0 {
		m.Mode = Closing // the launcher prints its text, then waits for Esc
		return
	}
	m.Mode = Quit
	m.End = ProgramQuit
}

// chooseTable is F1..F4, on the pictures and on the text pages.
func (m *Model) chooseTable(k Key) error {
	if m.Demo && k != F1 {
		return nil // the demo selector has no branches to the unavailable tables
	}
	if e := m.loadTable(int(k-F1) + 1); e != nil {
		return e
	}
	if m.Demo && m.Mode == TableAttract {
		// Demo TABLE1 init stores F1 as the start key (mov [3813],3b
		// at 0x3a74): a one-player game starts with no attract wait.
		return m.startPlayers(1)
	}
	return nil
}

func (m *Model) tickSelector() {
	m.SidebarTick++
	if m.Reveal < 20+len(rasterGroups) {
		m.Reveal++
	} else {
		m.Counter--
		if m.Counter <= 0 {
			m.advanceSelector(false)
		}
	}
}

func (m *Model) advanceSelector(enter bool) {
	if m.Mode == SelectorText {
		if m.OptionsPending {
			m.OptionsPending = false
			m.openOptions()
			return
		}
		m.Mode = Selector
		m.Counter = 540
		m.Reveal = 0
		return
	}
	m.PreviousPage = m.Page
	m.Page ^= 1
	// INTRO/TEXTLISTA has ten entries after its dynamic HITEXT slot.
	// TEXTPEK starts at slot1 and wraps at the following zero terminator.
	// The demo list has two entries: welcome and availability.
	if m.Demo {
		m.TextPage = m.TextPage%2 + 1
	} else {
		m.TextPage = m.TextPage%10 + 1
	}
	if enter {
		m.Mode = Selector
		m.Counter = 540
		m.Reveal = 0
		return
	}
	m.Mode = SelectorText
	m.Counter = 420
	m.TextTick = 0
	m.TextExitTick = 0
}

var rasterGroups = func() [][]int {
	var groups [][]int
	for cnt := -49; cnt < 111; cnt += 8 {
		var g []int
		for k := 0; k < 8; k++ {
			line := cnt + k*7
			if line >= 0 && line < 95 {
				g = append(g, line)
			}
		}
		groups = append(groups, g)
	}
	return groups
}()

func (v *View) selectorFrame(m *Model) *image.RGBA {
	out := black(640, 240)
	// SHOWPICS/julius replaces both DAC banks. The sidebar shares the active
	// raster bank too; its own IFF palette is no longer the displayed palette.
	for y := 0; y < 240; y++ {
		bank := m.Page * 2
		if y >= 120 {
			bank++
		}
		if m.Mode == SelectorText {
			// RASTRACLEAR retains the preceding preview banks. SHOWTEXT then
			// calls JULIUS with table slot6 (Party) and disables the split.
			bank = m.PreviousPage * 2
			if y >= 120 {
				bank++
			}
			if m.TextTick >= 20 {
				bank = 0
			}
		}
		p := v.Art.Tables[bank].Palette
		for x := 0; x < 128; x++ {
			idx := int(v.Art.Logo.Indices[y*v.Art.Logo.Width+x]) * 3
			out.SetRGBA(x, y, color.RGBA{p[idx], p[idx+1], p[idx+2], 255})
		}
	}
	v.sidebar(out, m.SidebarTick)
	if m.Mode == Selector || m.TextTick < 20 {
		visible := [95]bool{}
		page := m.Page
		if m.Mode == Selector {
			groups := len(rasterGroups)
			if m.Reveal < 20 {
				groups = 0
			} else if m.Reveal < 20+groups {
				groups = m.Reveal - 20
			}
			for _, g := range rasterGroups[:groups] {
				for _, line := range g {
					visible[line] = true
				}
			}
		} else {
			page = m.PreviousPage
			for i := range visible {
				visible[i] = true
			}
			for _, g := range rasterGroups[:m.TextTick] {
				for _, line := range g {
					visible[94-line] = false
				}
			}
		}
		for i := 0; i < 2; i++ {
			pic := v.Art.Tables[page*2+i].Frame()
			for line := 0; line < 95; line++ {
				if !visible[line] {
					continue
				}
				y := line
				if i == 1 {
					y = 94 - line
				}
				draw.Draw(out, image.Rect(160, 10+i*125+y, 600, 11+i*125+y), pic, image.Pt(0, y), draw.Src)
			}
		}
	} else {
		lines := v.textPage(m)
		y := 14
		high := v.demoTextPages() == nil && highTextPage(m.TextPage)
		font := v.Art.Font
		level := 63
		if m.TextTick < 45 {
			font = v.Art.MonoFont
			level = m.TextTick - 25
			if level < 0 {
				level = 0
			}
		} else if m.Counter == 0 {
			font = v.Art.MonoFont
			level = 19 - m.TextExitTick
			if level < 0 {
				level = 0
			}
		}
		if high {
			logo := v.Art.HighLogo
			if font == v.Art.MonoFont {
				logo = v.Art.HighMono
			} else {
				copy := *logo
				copy.Palette = v.Art.Tables[0].Palette
				logo = &copy
			}
			blit(out, logo, 184, 0, 400, 40, 0, 0)
			if font == v.Art.MonoFont {
				for yy := 0; yy < 40; yy++ {
					for xx := 0; xx < 400; xx++ {
						idx := logo.Indices[yy*logo.Width+xx]
						out.SetRGBA(184+xx, yy, monoColor(idx, level))
					}
				}
			}
			y += 10
		}
		for i, s := range lines {
			v.selectorTextFont(out, font, s, 164+(24-len(s))*18/2, y+i*18, level)
		}
	}
	// INTRO/creatretf writes CRTC start-address words 16,15,...,0.
	// Each planar address covers eight physical selector pixels. The 640px
	// scanline wraps into the next row, exactly as the original VRAM window.
	if m.SidebarTick <= 16 {
		shift := (16 - m.SidebarTick) * 8 * 4
		pan := black(640, 240)
		copy(pan.Pix, out.Pix[shift:])
		out = pan
	}
	return out
}
