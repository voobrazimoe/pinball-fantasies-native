package frontend

// Esc in attract and in pause leads to the same question; "no" goes back.
func (m *Model) askQuit(from Mode) {
	m.ReturnMode = from
	m.Mode = QuitQuestion
}

func (m *Model) pausedKey(k Key) {
	if k == Escape {
		m.askQuit(Playing)
		return
	}
	m.Mode = Playing
	m.PauseDelay = 30
}

func (m *Model) quitQuestionKey(k Key) {
	if m.ReturnMode == TableAttract && Initial(k) == 0 {
		return
	}
	if Initial(k) == 'Y' {
		m.End = Aborted
		m.selector()
		return
	}
	m.Mode = m.ReturnMode
	m.PauseDelay = 30
}
