package frontend

import (
	"pinballfantasies/internal/physics"
	"pinballfantasies/internal/presentation"
	"pinballfantasies/internal/tablelogic"
)

func (m *Model) finish(d tablelogic.Decimal) {
	m.End = Completed
	m.Final = d
	m.Rank = m.Scores[m.Selected-1].Rank(d)
	m.Entry = [3]byte{' ', ' ', ' '}
	m.Entered = 0
	if m.Rank >= 0 {
		m.Mode = Initials
		if m.sourceScoreStage == 1 {
			m.entrySetup = true
			m.sourceEntry(false)
		}
		if !m.highscorePlayed {
			m.Session.Cue("S_GAMEOVER2")
			m.highscorePlayed = true
		}
	} else {
		m.attract()
		m.Session.Cue("S_GAMEOVER")
	}
}

// DOS SPINTSEL_IN_HIGH visits PLAYER_AREA in player order and inserts against
// the updated global four-entry list. Equal scores do not displace an equal row.
func (m *Model) nextScore() {
	for m.scorePlayer < len(m.scoreQueue) {
		d := m.scoreQueue[m.scorePlayer]
		m.scorePlayer++
		if m.Scores[m.Selected-1].Rank(d) >= 0 {
			m.finish(d)
			return
		}
		if m.sourceScoreStage == 1 {
			m.Mode = GameEnd
			m.Counter = 1
			return
		}
	}
	if m.sourceScoreStage == 1 {
		if !m.highscorePlayed {
			m.Session.Cue("S_GAMEOVER")
		}
		m.Session.(scoreEntryFinisher).FinishScoreEntry()
		m.sourceScoreStage = 2
		m.Mode = GameEnd
		return
	}
	m.attract()
	if !m.highscorePlayed {
		m.Session.Cue("S_GAMEOVER")
	}
}

func (m *Model) loadScoreQueue() {
	if s, ok := m.Session.(playerScorer); ok {
		m.scoreQueue = s.PlayerScores()
	} else {
		m.scoreQueue = []tablelogic.Decimal{m.Final}
	}
	m.scorePlayer = 0
	m.highscorePlayed = false
}

func (m *Model) sourceEntry(stars bool) {
	if d, ok := m.Session.(matrixOwner); ok {
		d.MatrixDisplay().ScoreEntry(m.scorePlayer, m.Entry, stars)
	}
}

func (m *Model) startGameOverTimeline() {
	var names, scores [4]string
	for i, e := range m.Scores[m.Selected-1] {
		names[i], scores[i] = string(e.Name[:]), e.Digits.String()
	}
	players := make([]string, len(m.scoreQueue))
	for i, d := range m.scoreQueue {
		players[i] = d.String()
	}
	if s, ok := m.Session.(interface {
		GameOverTimeline([]string, [4]string, [4]string) *presentation.Timeline
	}); ok {
		m.gameOverTimeline = s.GameOverTimeline(players, names, scores)
		m.gameOverTimeline.Tick() // Demo task precedes NODOT in this source sync.
	}
	m.sourceScoreStage = 0
	m.Mode = TableAttract
	m.Counter = 0
}

func (m *Model) tickGameEnd() error {
	if m.sourceScoreStage == 2 {
		m.sessionSynced = true
		if e := m.Session.Sync(physics.Inputs{}); e != nil {
			return e
		}
		if _, done := m.Session.Result(); done {
			m.startGameOverTimeline()
		}
		return nil
	}
	m.Counter--
	if m.Counter == 0 {
		if m.sourceScoreStage == 0 {
			m.loadScoreQueue()
		}
		m.nextScore()
	}

	return nil
}

func (m *Model) tickEntryWait() {
	m.Counter--
	if m.sourceScoreStage == 1 && m.Counter == 30 {
		m.sourceEntry(true)
	}
	if m.Counter <= 2 {
		if m.sourceScoreStage == 1 {
			m.Mode = GameEnd
			m.Counter = 1
		} else {
			m.nextScore()
		}
	}
}
