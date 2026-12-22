package frontend

func (m *Model) originalCheat(program string) {
	// FANTASIE/TILTRUT, SNAILRUT, BALLSRUT and FAIRPLAYRUT.
	switch program {
	case "QUAKETS":
		m.cheatTiltDisabled = true
	case "SNAILTS":
		m.cheatFastBall = false
	case "BALLSTS":
		m.cheatBalls = 5
	case "FAIRPLAYTS":
		m.cheatTiltDisabled, m.cheatFastBall, m.cheatBalls = false, true, 3
	}
	if session, ok := m.Session.(matrixOwner); ok {
		d := session.MatrixDisplay()
		names, scores := m.highScoreText()
		if m.cheatTimeline == nil {
			current := d.Attract(m.Counter, names, scores)
			if m.gameOverTimeline != nil {
				current = m.gameOverTimeline.Display()
			}
			d.CarryMemory(current)
		}
		m.cheatTimeline = d.StartCheat(program, names, scores)
		m.gameOverTimeline = nil // Accepted replacement owns the sole matrix program.
	}
}
