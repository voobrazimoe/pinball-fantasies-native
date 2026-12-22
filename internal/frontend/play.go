package frontend

func (m *Model) tableFactory() Factory { return m.Factories[m.Selected-1] }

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
			next.MatrixDisplay().CarryMemory(m.attractMatrix(old.MatrixDisplay()))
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

func (m *Model) playingKey(k Key) {
	if matrixTestCheat(m, k) {
		return
	}
	m.selectPlayersKey(k)
	switch {
	case k == M:
		m.cycleMusic()
	case k == P && m.PauseDelay == 0:
		m.Mode = Paused
	case k == Escape && m.SessionReady() && !m.Demo: // the demo omits the chute quit route
		m.End = Aborted
		m.attract()
	}
}

// selectPlayersKey changes the player count while the first ball waits in
// the chute: F1..F8 set it, Enter adds one.
func (m *Model) selectPlayersKey(k Key) {
	if !m.selectionOpen || m.selectionDelay != 0 || (k != Enter && (k < F1 || k > F8)) {
		return
	}
	g, ok := m.Session.(interface {
		SelectPlayers(int)
		PlayerCount() int
	})
	if !ok {
		return
	}
	count := int(k-F1) + 1
	if k == Enter {
		count = g.PlayerCount() + 1
	}
	if count <= 8 {
		g.SelectPlayers(count)
		m.selectionDelay = 15
	}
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
