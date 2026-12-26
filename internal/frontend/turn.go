package frontend

import (
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"

	"pinballfantasies/internal/settings"
)

// nextTurn turns the picture for a monitor on its side. A tall picture is
// made for the whole table, so that comes with it; without it the earlier
// view is back.
func (m *Model) nextTurn() {
	before := hostabi.Turn(m.Settings.Turn)
	after := before.Next()
	m.Settings.Turn = byte(after)
	whole := m.Settings.ScrollMode == settings.ScrollOff
	switch {
	case before == hostabi.TurnNone:
		if m.turnScrolls = !whole; m.turnScrolls {
			m.setWholeTable(true)
		}
	case after == hostabi.TurnNone:
		if m.turnScrolls && whole {
			m.setWholeTable(false)
		}
		m.turnScrolls = false
	}
}

// turnKey is TurnSelect, which unlike the options saves at once.
func (m *Model) turnKey(k Key) bool {
	if k != TurnSelect {
		return false
	}
	m.nextTurn()
	m.saveSettings()
	return true
}

// DisplayTurn is what the host does with the picture: the saved choice where
// it can.
func (m *Model) DisplayTurn() hostabi.Turn {
	if !m.TurnAvailable {
		return hostabi.TurnNone
	}
	return hostabi.Turn(m.Settings.Turn)
}
