package frontend

import (
	"pinballfantasies/internal/gameplay"
	"pinballfantasies/internal/presentation"
	"pinballfantasies/internal/tablelogic"
)

func (m *Model) loadTable(table int) error {
	m.saveSettings()
	m.Selected = table
	m.cheatDecoder = gameplay.CheatDecoder{}
	m.cheatTimeline = nil
	m.cheatTiltDisabled, m.cheatFastBall, m.cheatBalls = false, false, 0
	m.Session = nil
	m.gameOverTimeline = nil
	m.sourceScoreStage = 0
	if m.tableFactory() == nil {
		return nil
	} // Original choice is retained; unavailable program never loads another table.
	s, e := m.tableFactory()(m.Scores[m.Selected-1][0].Digits)
	if e != nil {
		return e
	}
	m.Session = s
	m.Mode = TableAttract
	m.End = Active
	m.Final = tablelogic.Decimal{}
	m.Counter = 0
	if table, ok := s.(attractCuer); ok {
		s.Cue(table.AttractCue())
	} else {
		s.Cue("S_MAIN")
	}
	return nil
}

func (m *Model) attract() {
	m.Mode = TableAttract
	m.Counter = 0
	if s, ok := m.Session.(attractCuer); ok {
		m.Session.Cue(s.AttractCue())
	}
}

func (m *Model) attractKey(k Key) error {
	switch {
	case k == Escape:
		m.askQuit(TableAttract)
	case k >= F1 && k <= F8:
		return m.startPlayers(int(k-F1) + 1)
	case k == Enter:
		// checkstartkeys compares PLAYERS with eight before resetting
		// PLAYERS_CP. After an eight-player game Enter is ignored.
		if g, ok := m.Session.(playerCounter); ok && g.PlayerCount() == 8 {
			return nil
		}
		return m.startPlayers(1)
	default:
		if program := m.cheatDecoder.Make(uint8(k)); program != "" {
			m.originalCheat(program)
		}
	}
	return nil
}

func (m *Model) tickAttract() {
	m.Counter++
	if m.cheatTimeline != nil {
		m.cheatTimeline.Tick()
	}
	if m.gameOverTimeline != nil {
		m.gameOverTimeline.Tick()
	}
}

// attractMatrix is what d shows during attract: a cheat's text, the scores of
// the game that just ended, or the original demo sequence.
func (m *Model) attractMatrix(d *presentation.Display) *presentation.Display {
	names, scores := m.highScoreText()
	matrix := d.Attract(m.Counter, names, scores)
	switch {
	case m.cheatTimeline != nil:
		return m.cheatTimeline.Display()
	case m.gameOverTimeline != nil:
		return m.gameOverTimeline.Display()
	case m.End == Completed:
		players := []string{m.Final.String()}
		if len(m.scoreQueue) > 0 {
			players = m.playerScoreText()
		}
		return d.GameOverPlayers(m.Counter, players, names, scores)
	}
	return matrix
}
