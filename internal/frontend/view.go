package frontend

import "pinballfantasies/internal/settings"

// viewKey is V: at a table it switches between the whole table and the
// scrolling view, and saves the choice like the SCROLLING option. Where a
// letter is an answer (initials, the quit question) V keeps its meaning. No
// original cheat has a V.
func (m *Model) viewKey(k Key) bool {
	if k != V {
		return false
	}
	switch m.Mode {
	case TableAttract, Playing, Paused, GameEnd:
	default:
		return false
	}
	m.setWholeTable(m.Settings.ScrollMode != settings.ScrollOff)
	m.saveSettings()
	m.ViewPicks++
	return true
}

func (m *Model) setWholeTable(whole bool) {
	if !whole {
		m.Settings.ScrollMode = settings.Defaults().ScrollMode
		if m.scrollKnown {
			m.Settings.ScrollMode = m.lastScroll
		}
	} else {
		m.rememberScroll(m.Settings)
		m.Settings.ScrollMode = settings.ScrollOff
	}
	// The game in progress has its own copy of the options. Only its camera
	// reads the scroll mode.
	if s, ok := m.Session.(playfieldOwner); ok && s.PlayfieldPhysics() != nil {
		s.PlayfieldPhysics().Settings.ScrollMode = m.Settings.ScrollMode
	}
}

// rememberScroll keeps the scroll mode of c for the way back from the whole
// table.
func (m *Model) rememberScroll(c settings.Config) {
	if c.ScrollMode != settings.ScrollOff {
		m.lastScroll, m.scrollKnown = c.ScrollMode, true
	}
}
