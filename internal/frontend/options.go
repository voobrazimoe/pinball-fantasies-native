package frontend

import (
	"image"

	"pinballfantasies/internal/settings"
)

// matrixField is MATRIX in the order of settings.Config.Values.
const matrixField = 6

// turnField is ROTATE.
const turnField = 7

// padHintsField is PAD HINTS, the panel with the gamepad's buttons.
const padHintsField = 8

// headphonesField is HEADPHONES, the softer stereo.
const headphonesField = 9

func (m *Model) openOptions() {
	m.OptionsOrigin = m.Mode
	m.optionEntry = m.Settings
	m.Mode = Options
	m.OptionRow = 0
	m.OptionTick = 0
	m.OptionsLeaving = false
}

// Options rows by settings field: the DOS menu, then MATRIX, PAD HINTS and
// HEADPHONES, then CRT and ROTATE where the host has them. SAVE AND EXIT
// follows them.
func (m *Model) optionFields() []int {
	fields := []int{0, 1, 2, 3, 4, matrixField, padHintsField, headphonesField}
	if m.CRTAvailable {
		fields = append(fields, 5)
	}
	if m.TurnAvailable {
		fields = append(fields, turnField)
	}
	return fields
}

func (m *Model) optionSaveRow() int { return len(m.optionFields()) }

// optionY is the top of a row of the options; the title stands above the
// first. DOS leaves an empty row between them, which the longest list has no
// room for.
func (m *Model) optionY(row int) int {
	top := 50
	if m.optionSaveRow() > 9 {
		top = 28
	}
	return top + row*18
}

func (m *Model) optionsKey(k Key) {
	if m.OptionTick < 45 || m.OptionsLeaving {
		return
	}
	rows := m.optionSaveRow() + 1
	if k == WholeSelect {
		if m.OptionRow < m.optionSaveRow() && m.optionFields()[m.OptionRow] == matrixField {
			scroll := m.Settings.ScrollMode
			m.Settings.ScrollMode = settings.ScrollOff
			m.Settings.Cycle(matrixField)
			m.Settings.ScrollMode = scroll
			return
		}
		k = Enter
	}
	switch k {
	case Up:
		m.OptionRow = (m.OptionRow + rows - 1) % rows
	case Down:
		m.OptionRow = (m.OptionRow + 1) % rows
	case Enter, Space:
		if m.OptionRow != m.optionSaveRow() {
			if field := m.optionFields()[m.OptionRow]; field == turnField {
				m.nextTurn()
			} else {
				m.Settings.Cycle(field)
			}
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

// optionsFrame shows MATRIX for the whole table when whole is set: the host
// then shows that view whatever SCROLLING says.
func (v *View) optionsFrame(m *Model, whole bool) *image.RGBA {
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
	if whole {
		c := m.Settings
		c.ScrollMode = settings.ScrollOff
		values[matrixField] = c.Values()[matrixField]
	}
	names := [...]string{"  BALLS:        ", "  ANGLE:        ", "  SCROLLING:    ", "  MUSIC:        ", "  RESOLUTION:   ", "  CRT:          ", "  MATRIX:       ", "  ROTATE:       ", "  PAD HINTS:    ", "  HEADPHONES:   "}
	rows := []string{"OPTIONS MENU", ""}
	for _, field := range m.optionFields() {
		rows = append(rows, names[field]+values[field])
	}
	rows = append(rows, "  SAVE AND EXIT         ")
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
		y := m.optionY(i - 2)
		if i == 0 {
			y = min(14, m.optionY(-1)-6)
		}
		v.optionsText(out, font, s, 164+(24-len(s))*9, y, level, font == v.Art.MonoFont)
	}
	if m.OptionTick >= 45 && !m.OptionsLeaving {
		v.selectorTextFont(out, v.Art.Font, ">", 175, m.optionY(m.OptionRow), 63)
	}
	return out
}
