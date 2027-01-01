package frontend

// Keys are DOS make codes. Releases/held flippers are separate input, avoiding
// host key repeat as a game-visible clock.
type Key uint8

const (
	Escape Key = 1
	Enter  Key = 28
	H      Key = 35
	M      Key = 50
	P      Key = 25
	S      Key = 31
	V      Key = 47
	Space  Key = 57
	F1     Key = 59
	F2     Key = 60
	F3     Key = 61
	F4     Key = 62
	F5     Key = 63
	F6     Key = 64
	F7     Key = 65
	F8     Key = 66
	Up     Key = 72
	Down   Key = 80

	// WholeSelect is Enter in the options while the host shows the whole
	// table whatever SCROLLING says, as a tall screen does: MATRIX then
	// changes the place in that view. No keyboard sends it.
	WholeSelect Key = 0xF0

	// TurnSelect picks the next turn of the picture on any screen, for a
	// program around the game. No keyboard sends it.
	TurnSelect Key = 0xF1
)

// ALFA_KEYS matches all four pinned DOS PRGs: A-Z and Space as '*'.
// Top-row numeric scans 2..11 are zero/rejected; see docs/dos-initials-audit.md.
func Initial(k Key) byte {
	const keys = "\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00QWERTYUIOP\x00\x00\x00\x00ASDFGHJKL\x00\x00\x00\x00\x00ZXCVBNM\x00\x00\x00\x00\x00\x00*"
	if int(k) < len(keys) {
		return keys[k]
	}
	return 0
}

// handleKeys passes make codes in order to the screen that is showing. A
// screen transition consumes the rest of the tick, as does the first fade-out
// frame of selector text. Each screen's key method lives in the file named
// after the screen, next to its tick and its frame.
func (m *Model) handleKeys(keys []Key) (consumedTick bool, err error) {
	if m.sourceScoreStage == 1 && m.Mode == Initials && len(keys) > 1 {
		keys = keys[len(keys)-1:]
	} // SCAN_CODE is one byte.
	for _, k := range keys {
		if m.ownKey(k) {
			continue
		}
		mode := m.Mode
		if consumed, err := m.screenKey(k); consumed || err != nil {
			return true, err
		}
		if m.Mode != mode {
			return true, nil
		}
	}
	return false, nil
}

// ownKey does what a key of the port does, and reports whether k is one on
// this screen. In attract the letters of the original cheats must get through.
func (m *Model) ownKey(k Key) bool {
	return m.crtKey(k) || m.viewKey(k) || m.headphonesKey(k) || m.turnKey(k)
}

// screenKey reports true when the key also consumes the tick without a
// change of screen.
func (m *Model) screenKey(k Key) (consumedTick bool, err error) {
	switch m.Mode {
	case Startup:
		m.startupKey(k)
	case Selector:
		return false, m.selectorKey(k)
	case SelectorText:
		return m.selectorTextKey(k)
	case Closing:
		m.closingKey(k)
	case Options:
		m.optionsKey(k)
	case TableAttract:
		return false, m.attractKey(k)
	case Playing:
		m.playingKey(k)
	case Paused:
		m.pausedKey(k)
	case QuitQuestion:
		m.quitQuestionKey(k)
	case Initials:
		m.initialsKey(k)
	}
	return false, nil
}
