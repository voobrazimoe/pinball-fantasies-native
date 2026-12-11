package frontend

func (m *Model) selector() {
	m.Mode = Selector
	m.Counter = 540
	m.Session = nil
	m.Reveal = 0
	m.SidebarTick = 0
}

// restartIntro is a fresh INTRO process after the demo's QUIT.
func (m *Model) restartIntro() {
	m.End = Completed
	m.Session, m.sessionSynced = nil, false
	m.Mode, m.Counter = Startup, 540
	m.Segment, m.SegmentTick, m.IntroClock = 0, 0, 0
	m.Page, m.PreviousPage, m.TextPage, m.Reveal, m.SidebarTick = 0, 0, 0, 0, 0
}

func (m *Model) advanceSelector(enter bool) {
	if m.Mode == SelectorText {
		if m.OptionsPending {
			m.OptionsPending = false
			m.openOptions()
			return
		}
		m.Mode = Selector
		m.Counter = 540
		m.Reveal = 0
		return
	}
	m.PreviousPage = m.Page
	m.Page ^= 1
	// INTRO/TEXTLISTA has ten entries after its dynamic HITEXT slot.
	// TEXTPEK starts at slot1 and wraps at the following zero terminator.
	// The demo list has two entries: welcome and availability.
	if m.Demo {
		m.TextPage = m.TextPage%2 + 1
	} else {
		m.TextPage = m.TextPage%10 + 1
	}
	if enter {
		m.Mode = Selector
		m.Counter = 540
		m.Reveal = 0
		return
	}
	m.Mode = SelectorText
	m.Counter = 420
	m.TextTick = 0
	m.TextExitTick = 0
}

// INTRO wait_music uses a 50 Hz music counter; palette fades use synca.
type startupPart struct{ picture, frames, until, from, to int }

var startupParts = []startupPart{
	{0, 0, 1, 0, 0}, {0, 20, 0, 0, 63}, {0, 0, 302, 63, 63}, {0, 20, 0, 63, 0},
	{1, 10, 0, 127, 63}, {1, 0, 620, 63, 63}, {1, 20, 0, 63, 0},
	{2, 10, 0, 127, 63}, {2, 0, 891, 63, 63}, {2, 20, 0, 63, 0},
	{3, 8, 0, 0, 63}, {3, 0, 0, 63, 63}, {3, 20, 0, 63, 0},
	{4, 20, 0, 0, 63}, {4, 0, 1500, 63, 63}, {4, 20, 0, 63, 0},
}

func (m *Model) advanceStartup() {
	m.SegmentTick++
	p := startupParts[m.Segment]
	if (p.frames > 0 && m.SegmentTick >= p.frames) || (p.frames == 0 && m.IntroClock*50/60 > uint64(p.until)) {
		m.Segment++
		m.SegmentTick = 0
		if m.Segment == len(startupParts) {
			m.selector()
		}
	}
}

func (m *Model) tickSelector() {
	m.SidebarTick++
	if m.Reveal < 20+len(rasterGroups) {
		m.Reveal++
	} else {
		m.Counter--
		if m.Counter <= 0 {
			m.advanceSelector(false)
		}
	}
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
