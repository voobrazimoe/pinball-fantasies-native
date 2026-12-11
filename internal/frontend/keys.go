package frontend

// Keys are DOS make codes. Releases/held flippers are separate input, avoiding
// host key repeat as a game-visible clock.
type Key uint8

const (
	Escape Key = 1
	Enter  Key = 28
	M      Key = 50
	P      Key = 25
	S      Key = 31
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

// handleKeys dispatches make codes in order. A screen transition consumes the
// rest of the tick, as does the first fade-out frame of selector text.
func (m *Model) handleKeys(keys []Key) (consumedTick bool, err error) {
	if m.sourceScoreStage == 1 && m.Mode == Initials && len(keys) > 1 {
		keys = keys[len(keys)-1:]
	} // SCAN_CODE is one byte.
	for _, k := range keys {
		// In attract mode and high-score entry S keeps its original meaning.
		if k == S && m.CRTAvailable && (m.Mode == Playing || m.Mode == Paused) {
			m.Settings.CycleCRT()
			m.saveSettings()
			continue
		}
		keyMode := m.Mode
		switch m.Mode {
		case Startup:
			if k == Space {
				m.selector()
			}
		case Selector, SelectorText:
			if k == Escape {
				m.saveSettings()
				if len(m.ClosingText) > 0 {
					m.Mode = Closing // the launcher prints its text, then waits for Esc
					return true, nil
				}
				m.Mode = Quit
				m.End = ProgramQuit
				return true, nil
			}
			if k == F5 {
				if m.Mode == SelectorText {
					if m.TextTick >= 45 {
						m.OptionsPending = true
						m.Counter = 0
						m.TextExitTick = 0
					}
					break
				}
				m.openOptions()
				break
			}
			if m.Demo && k >= F2 && k <= F4 {
				break // the demo selector has no branches to the unavailable tables
			}
			if k >= F1 && k <= F4 {
				if e := m.loadTable(int(k-F1) + 1); e != nil {
					return true, e
				}
				if m.Demo && m.Mode == TableAttract {
					// Demo TABLE1 init stores F1 as the start key (mov [3813],3b
					// at 0x3a74): a one-player game starts with no attract wait.
					if e := m.startPlayers(1); e != nil {
						return true, e
					}
				}
				break
			}
			if k == Space || k == Enter {
				if m.Mode == SelectorText {
					// INTRO reads these make codes only in wait_sync2, after
					// fade3. Skipping its hold still executes fade3b20.
					if m.TextTick >= 45 && m.Counter > 0 {
						m.Counter, m.TextExitTick = 0, 0
						if k == Enter {
							m.Page ^= 1
						}
						return true, nil // First fade3b frame uses CX=0 (19/20).
					}
				} else {
					m.advanceSelector(k == Enter)
				}
			}
		case Closing:
			if k == Escape {
				m.Mode = Quit
				m.End = ProgramQuit
				return true, nil
			}
		case Options:
			if m.OptionTick < 45 || m.OptionsLeaving {
				continue
			}
			switch k {
			case Up:
				m.OptionRow = (m.OptionRow + m.optionSaveRow()) % (m.optionSaveRow() + 1)
			case Down:
				m.OptionRow = (m.OptionRow + 1) % (m.optionSaveRow() + 1)
			case Enter, Space:
				if m.OptionRow != m.optionSaveRow() {
					m.Settings.Cycle(m.OptionRow)
					break
				}
				fallthrough
			case Escape:
				if m.Settings != m.optionEntry {
					m.saveSettings()
				}
				m.OptionsLeaving = true
				m.OptionTick = 0
			}
		case TableAttract:
			if k == Escape {
				m.ReturnMode = TableAttract
				m.Mode = QuitQuestion
			} else if (k >= F1 && k <= F8) || k == Enter {
				// checkstartkeys compares PLAYERS with eight before resetting
				// PLAYERS_CP. After an eight-player game Enter is ignored.
				if k == Enter {
					if g, ok := m.Session.(playerCounter); ok && g.PlayerCount() == 8 {
						continue
					}
				}
				count := 1
				if k != Enter {
					count = int(k-F1) + 1
				}
				if e := m.startPlayers(count); e != nil {
					return true, e
				}
			} else if program := m.cheatDecoder.Make(uint8(k)); program != "" {
				m.originalCheat(program)
			}
		case Playing:
			if matrixTestCheat(m, k) {
				continue
			}
			if m.selectionOpen && m.selectionDelay == 0 && ((k >= F1 && k <= F8) || k == Enter) {
				if g, ok := m.Session.(interface {
					SelectPlayers(int)
					PlayerCount() int
				}); ok {
					count := int(k-F1) + 1
					if k == Enter {
						count = g.PlayerCount() + 1
					}
					if count <= 8 {
						g.SelectPlayers(count)
						m.selectionDelay = 15
					}
				}
			}
			if k == M {
				m.cycleMusic()
			}
			if k == P && m.PauseDelay == 0 {
				m.Mode = Paused
			} else if k == Escape && m.SessionReady() && !m.Demo { // the demo omits the chute quit route
				m.End = Aborted
				m.attract()
			}
		case Paused:
			if k == Escape {
				m.ReturnMode = Playing
				m.Mode = QuitQuestion
			} else {
				m.Mode = Playing
				m.PauseDelay = 30
			}
		case QuitQuestion:
			if m.ReturnMode == TableAttract && Initial(k) == 0 {
				continue
			}
			if Initial(k) == 'Y' {
				m.End = Aborted
				m.selector()
			} else {
				m.Mode = m.ReturnMode
				m.PauseDelay = 30
			}
		case Initials:
			if c := Initial(k); c != 0 {
				m.Entry[m.Entered] = c
				m.Entered++
				if m.sourceScoreStage == 1 {
					m.sourceEntry(false)
				}
				if m.Entered == 3 {
					scores := m.Scores[m.Selected-1]
					scores.Insert(m.Rank, m.Final, m.Entry)
					if m.Store != nil {
						if e := m.Store.Save(m.Selected, scores); e != nil {
							storageWarning("high scores", e)
						}
					}
					m.Scores[m.Selected-1] = scores
					m.Mode = EntryWait
					m.Counter = 60
				}
			}
		}
		if m.Mode != keyMode {
			return true, nil
		}
	}
	return false, nil
}
