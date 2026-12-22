package frontend

import (
	"pinballfantasies/internal/physics"
	"pinballfantasies/internal/presentation"
	"pinballfantasies/internal/tablelogic"
	"strconv"
)

func (m *Model) loadScoreQueue() {
	if s, ok := m.Session.(playerScorer); ok {
		m.scoreQueue = s.PlayerScores()
	} else {
		m.scoreQueue = []tablelogic.Decimal{m.Final}
	}
	m.scorePlayer = 0
	m.highscorePlayed = false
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

func (m *Model) initialsKey(k Key) {
	c := Initial(k)
	if c == 0 {
		return
	}
	m.Entry[m.Entered] = c
	m.Entered++
	if m.sourceScoreStage == 1 {
		m.sourceEntry(false)
	}
	if m.Entered == len(m.Entry) {
		m.saveScore()
		m.Mode = EntryWait
		m.Counter = 60
	}
}

func (m *Model) saveScore() {
	scores := m.Scores[m.Selected-1]
	scores.Insert(m.Rank, m.Final, m.Entry)
	if m.Store != nil {
		if e := m.Store.Save(m.Selected, scores); e != nil {
			storageWarning("high scores", e)
		}
	}
	m.Scores[m.Selected-1] = scores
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

func (m *Model) startGameOverTimeline() {
	names, scores := m.highScoreText()
	if s, ok := m.Session.(interface {
		GameOverTimeline([]string, [4]string, [4]string) *presentation.Timeline
	}); ok {
		m.gameOverTimeline = s.GameOverTimeline(m.playerScoreText(), names, scores)
		m.gameOverTimeline.Tick() // Demo task precedes NODOT in this source sync.
	}
	m.sourceScoreStage = 0
	m.Mode = TableAttract
	m.Counter = 0
}

func (m *Model) sourceEntry(stars bool) {
	if d, ok := m.Session.(matrixOwner); ok {
		d.MatrixDisplay().ScoreEntry(m.scorePlayer, m.Entry, stars)
	}
}

// entryText is score entry without a source matrix program.
func (m *Model) entryText() string {
	if m.Mode == EntryWait && m.Counter <= 30 {
		return "********************"
	}
	return "HIGHSCORE PL " + strconv.Itoa(max(1, m.scorePlayer)) + " (" + string(m.Entry[:]) + ")"
}

// highScoreText is the selected table's list as the matrix shows it.
func (m *Model) highScoreText() (names, scores [4]string) {
	for i, e := range m.Scores[m.Selected-1] {
		names[i], scores[i] = string(e.Name[:]), e.Digits.String()
	}
	return
}

func (m *Model) playerScoreText() []string {
	players := make([]string, len(m.scoreQueue))
	for i, d := range m.scoreQueue {
		players[i] = d.String()
	}
	return players
}
