package frontend

import (
	"image"
)

func (m *Model) openOptions() {
	m.OptionsOrigin = m.Mode
	m.optionEntry = m.Settings
	m.Mode = Options
	m.OptionRow = 0
	m.OptionTick = 0
	m.OptionsLeaving = false
}

// Options rows: BALLS..RESOLUTION, CRT where the host can show it, then
// SAVE AND EXIT. Without CRT the menu is the original DOS one.
func (m *Model) optionSaveRow() int {
	if m.CRTAvailable {
		return 6
	}
	return 5
}

func (m *Model) optionsKey(k Key) {
	if m.OptionTick < 45 || m.OptionsLeaving {
		return
	}
	rows := m.optionSaveRow() + 1
	switch k {
	case Up:
		m.OptionRow = (m.OptionRow + rows - 1) % rows
	case Down:
		m.OptionRow = (m.OptionRow + 1) % rows
	case Enter, Space:
		if m.OptionRow != m.optionSaveRow() {
			m.Settings.Cycle(m.OptionRow)
			return
		}
		m.leaveOptions()
	case Escape:
		m.leaveOptions()
	}
}

func (m *Model) leaveOptions() {
	m.rememberScroll(m.optionEntry)
	if m.Settings != m.optionEntry {
		m.saveSettings()
	}
	m.OptionsLeaving = true
	m.OptionTick = 0
}

func (m *Model) tickOptions() {
	m.SidebarTick++
	m.OptionTick++
	if m.OptionsLeaving && m.OptionTick >= 40 {
		m.Mode = Selector
		m.Counter = 540
		m.Reveal = 0
	}
}

func (v *View) optionsFrame(m *Model) *image.RGBA {
	// SHOWMENU fades the preceding page for five syncs before exposing text.
	if m.OptionTick < 5 && !m.OptionsLeaving {
		previous := *m
		previous.Mode = m.OptionsOrigin
		return v.selectorFrame(&previous)
	}
	// JULIUS slot6 installs Party's palette without the selector raster split.
	out := black(640, 240)
	p := v.Art.Tables[0].Palette
	for y := 0; y < 240; y++ {
		for x := 0; x < 128; x++ {
			q := int(v.Art.Logo.Indices[y*v.Art.Logo.Width+x]) * 3
			o := out.PixOffset(x, y)
			copy(out.Pix[o:o+3], p[q:q+3])
		}
	}
	v.sidebarInfo(out, m.SidebarTick, v.Art.OptionsInfo)
	values := m.Settings.Values()
	crtRow := ""
	if m.CRTAvailable {
		crtRow = "  CRT:          " + values[5]
	}
	rows := []string{"OPTIONS MENU", "", "  BALLS:        " + values[0], "  ANGLE:        " + values[1], "  SCROLLING:    " + values[2], "  MUSIC:        " + values[3], "  RESOLUTION:   " + values[4], crtRow, "  SAVE AND EXIT         "}
	font := v.Art.Font
	level := 63
	if m.OptionTick < 45 && !m.OptionsLeaving {
		font = v.Art.MonoFont
		level = m.OptionTick - 5
		if level < 0 {
			level = 0
		}
	}
	if m.OptionsLeaving {
		font = v.Art.MonoFont
		level = 39 - m.OptionTick
	}
	// Original fade3 uses a forty-step denominator, unlike SHOWTEXT's20.
	for i, s := range rows {
		if i >= 2 && i < 2+m.optionSaveRow() {
			for len(s) < 24 {
				s += " "
			}
		}
		v.optionsText(out, font, s, 164+(24-len(s))*9, 14+i*18, level, font == v.Art.MonoFont)
	}
	if m.OptionTick >= 45 && !m.OptionsLeaving {
		y := 50 + m.OptionRow*18
		if m.OptionRow == m.optionSaveRow() {
			y = 50 + 6*18 // SAVE AND EXIT keeps its DOS place
		}
		v.selectorTextFont(out, v.Art.Font, ">", 175, y, 63)
	}
	return out
}
