package frontend

import "fmt"

func (m *Model) selectorTextKey(k Key) (consumedTick bool, err error) {
	switch {
	case k == Escape:
		m.leaveSelector()
	case k >= F1 && k <= F4:
		return false, m.chooseTable(k)
	case m.TextTick < 45:
		// The page is still fading in.
	case k == F5:
		m.OptionsPending = true
		m.Counter, m.TextExitTick = 0, 0
	case (k == Space || k == Enter) && m.Counter > 0:
		// INTRO reads these make codes only in wait_sync2, after
		// fade3. Skipping its hold still executes fade3b20.
		m.Counter, m.TextExitTick = 0, 0
		if k == Enter {
			m.Page ^= 1
		}
		return true, nil // First fade3b frame uses CX=0 (19/20).
	}
	return false, nil
}

func (m *Model) tickSelectorText() {
	m.SidebarTick++
	if m.TextTick < 45 {
		m.TextTick++
	} else if m.Counter > 0 {
		m.Counter--
	} else if m.TextExitTick < 20 {
		m.TextExitTick++
	} else {
		m.advanceSelector(false)
	}
}

// demoTextPages is the demo's own SHOWTEXT cycle, nil for full installations.
func (v *View) demoTextPages() [][]string {
	if v.Art == nil {
		return nil
	}
	return v.Art.TextPages
}

func highTextPage(page int) bool {
	return page == 1 || page == 2 || page == 5 || page == 6 || page == 9 || page == 10
}

func (v *View) textPage(m *Model) []string {
	if pages := v.demoTextPages(); pages != nil {
		return pages[(m.TextPage+len(pages)-1)%len(pages)]
	}
	if highTextPage(m.TextPage) {
		var lines []string
		names := []string{"PARTY LAND", "SPEED DEVILS", "BILLION DOLLAR", "STONES N BONES"}
		// WAITEND toggles BANPEK but selects the HITEXT of the old pair.
		for t := m.PreviousPage * 2; t < m.PreviousPage*2+2; t++ {
			lines = append(lines, "", fmt.Sprintf("     %-19s", names[t]))
			for rank, e := range m.Scores[t] {
				lines = append(lines, fmt.Sprintf("  %d. %s - %12d ", rank+1, e.Name, e.Digits.Uint64()))
			}
		}

		return lines
	}
	switch m.TextPage {
	case 3:
		return []string{"PINBALL FANTASIES PC", "BY FRONTLINE DESIGN", "", "PROGRAMMING BY:", "DANIEL FORSGREN", "GABRIEL BERGQVIST", "JOHAN LUNDMARK", "", "PRODUCED BY:", "BARRY SIMPSON", "AND", "STEWART GILRAY"}
	case 4:
		return []string{"", "", "ORIGINAL AMIGA GAME BY", "DIGITAL ILLUSIONS", "", "ANDREAS AXELSSON", "MARKUS NYSTROM", "OLOF GUSTAVSSON", "ULF MANDORFF", "FREDRIK LILIEGREN", "", ""}
	case 7:
		return []string{"SELECTOR INSTRUCTIONS", "", "F1 - PARTYLAND     ", "F2 - SPEED DEVILS  ", "F3 - BILLION DOLLAR", "F4 - STONES N BONES", "F5 - OPTIONS MENU  ", "", "SPACE TO SKIP", "ESC TO QUIT", "", ""}
	default:
		return []string{"", "", "", "", "-WINNERS-", "-DO NOT USE-", "-DRUGS-", "", "", "", "", ""}
	}
}
