package frontend

import (
	"pinballfantasies/internal/gameplay"
	"pinballfantasies/internal/settings"
	"pinballfantasies/internal/tablelogic"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/music"
)

func (m *Model) tableFactory() Factory {
	if m.Factories[m.Selected-1] != nil {
		return m.Factories[m.Selected-1]
	}
	if m.Selected == 1 {
		return m.Factory
	}
	return nil
}

func (m *Model) startPlayers(count int) error {
	s, e := m.tableFactory()(m.Scores[m.Selected-1][0].Digits)
	if e != nil {
		return e
	}
	if g, ok := s.(loadedStateCarrier); ok {
		g.CarryLoadedTableState(m.Session)
	}
	// LATE_RASTER_INTERRUPT_DEMO starts FIRST_NO_OF_PLAYERSTS in the same
	// loaded VGA memory. NEW_BALL's VISAKEYS branch retains this program.
	if next, ok := s.(matrixOwner); ok {
		if old, ok := m.Session.(matrixOwner); ok {
			var names, scores [4]string
			for i, e := range m.Scores[m.Selected-1] {
				names[i], scores[i] = string(e.Name[:]), e.Digits.String()
			}
			matrix := old.MatrixDisplay().Attract(m.Counter, names, scores)
			if m.cheatTimeline != nil {
				matrix = m.cheatTimeline.Display()
			}
			if m.End == Completed && m.cheatTimeline == nil && m.gameOverTimeline == nil {
				players := []string{m.Final.String()}
				if len(m.scoreQueue) > 0 {
					players = make([]string, len(m.scoreQueue))
					for i, score := range m.scoreQueue {
						players[i] = score.String()
					}
				}
				matrix = old.MatrixDisplay().GameOverPlayers(m.Counter, players, names, scores)
			}
			if m.gameOverTimeline != nil && m.cheatTimeline == nil {
				matrix = m.gameOverTimeline.Display()
			}
			next.MatrixDisplay().CarryMemory(matrix)
		}
	}
	m.Session = s
	if g, ok := s.(cheatRuleSetter); ok {
		g.SetCheatRules(m.cheatTiltDisabled, m.cheatFastBall, m.cheatBalls)
	}
	m.cheatTimeline = nil
	m.gameOverTimeline = nil
	m.sourceScoreStage = 0
	if g, ok := s.(playerStarter); ok {
		g.StartPlayers(count)
	}
	m.scoreQueue = nil
	m.highscorePlayed = false
	m.scorePlayer = 1
	m.selectionOpen, m.selectionDelay = !m.Demo, 15
	m.Mode = Playing
	m.End = Active
	return nil
}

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

// PlayerSelectionOpen reports the initial player-count selection window.
func (m *Model) PlayerSelectionOpen() bool {
	if !m.selectionOpen || m.Demo || m.selectionDelay != 0 {
		return false
	}
	if s, ok := m.Session.(interface{ PlayerCount() int }); ok {
		return s.PlayerCount() < 8
	}
	return true
}

// SessionReady is the narrow lifecycle capability for Escape in the chute.
func (m *Model) SessionReady() bool {
	s, ok := m.Session.(chuteReporter)
	return ok && s.InChute()
}

// SessionConfig snapshots persistent settings while preserving MUSIC_TOGGLE
// across another game within the loaded table program. Reload from INTRO has
// no session and restores the persisted S_IM byte.
func (m *Model) SessionConfig() settings.Config {
	c := m.Settings
	if live, ok := m.Session.(musicReporter); ok {
		c.Music = 0
		if live.MusicDisabled() {
			c.Music = 1
		}
	}
	return c
}

// cycleMusic is M: music and jingles, jingles only, effects only. The
// session's music option (background off) is where it starts.
func (m *Model) cycleMusic() {
	g, ok := m.Session.(interface {
		ToggleMusic()
		MusicDisabled() bool
		MuteMusic(bool)
		MusicMuted() bool
	})
	if !ok {
		return
	}
	cur := music.All
	if g.MusicMuted() {
		cur = music.Effects
	} else if g.MusicDisabled() {
		cur = music.Jingles
	}
	next := cur.Next()
	if next.Background() == g.MusicDisabled() {
		g.ToggleMusic()
	}
	g.MuteMusic(!next.JinglesOn())
	m.MusicMode = next
	m.MusicPicks++
}

func (m *Model) tickPlaying(in Input) error {
	if m.selectionDelay > 0 {
		m.selectionDelay--
	}
	ready := m.SessionReady()
	if g, ok := m.Session.(playerSelector); ok {
		ready = g.PlayerSelectionReady()
	}
	if !ready {
		m.selectionOpen = false
	}
	if m.PauseDelay > 0 {
		m.PauseDelay--
	}
	m.sessionSynced = true
	if e := m.Session.Sync(in.controls()); e != nil {
		return e
	}
	matrixTestTrace(m)
	if g, ok := m.Session.(demoSession); ok && g.DemoFinished() {
		// Linked QUIT(0): TABLE1 exits and the launcher runs INTRO again.
		m.restartIntro()
		return nil
	}
	if d, done := m.Session.Result(); done {
		m.Final = d
		m.End = Completed
		m.Mode = GameEnd
		m.Counter = 5
		if src, ok := m.Session.(scoreEntryReporter); ok && src.ScoreEntryPending() {
			m.sourceScoreStage = 1
			m.loadScoreQueue()
			m.Counter = 1 // First SPINTSEL_IN_HIGH visit is next sync.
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
