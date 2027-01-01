// Package frontend owns INTRO's selector and FANTASIE's single-player lifecycle.
// It calls a table session at whole deterministic sync boundaries.
package frontend

import (
	"image"
	"pinballfantasies/internal/gameplay"
	"pinballfantasies/internal/physics"
	"pinballfantasies/internal/presentation"
	"pinballfantasies/internal/settings"
	"pinballfantasies/internal/tablelogic"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/music"
)

type Mode uint8

const (
	Startup Mode = iota
	Selector
	SelectorText
	Options
	TableAttract
	Playing
	Paused
	QuitQuestion
	GameEnd
	Initials
	EntryWait
	Quit
	// Closing is the demo launcher's exit text after INTRO quits (Esc).
	Closing
)

type Reason uint8

const (
	Active Reason = iota
	Completed
	Aborted
	ProgramQuit
)

type Input struct {
	Gameplay                                gameplay.Controls
	Keys                                    []Key
	Left, Right, Down, Release, Tilt, Close bool
	FocusLost                               bool
}

type Session interface {
	Sync(physics.Inputs) error
	Release(uint8, uint8)
	Frame() *image.RGBA
	Result() (tablelogic.Decimal, bool)
	PCM() []byte
	Cue(string)
}

type Factory func(top tablelogic.Decimal) (Session, error)

// Model is the frontend's whole state. Fields are grouped by the screen, or the
// file, that owns them.
type Model struct {
	Mode    Mode
	Tick    uint64
	Counter int // the current screen's countdown, or attract's elapsed syncs
	End     Reason
	// Demo is the official 10-minute demo INTRO: Party Land only, its own
	// two SHOWTEXT pages, one player started directly, and QUIT returning
	// to INTRO.
	Demo bool

	// Settings and CRT (storage.go, crt.go).
	Settings      settings.Config
	SettingsStore *settings.Store
	// CRTAvailable is set by a host that applies CRT profiles on the GPU.
	CRTAvailable bool
	// TurnAvailable is set by a host that can turn the picture.
	TurnAvailable bool

	// Startup pictures (startup.go).
	Segment, SegmentTick int
	IntroClock           uint64

	// Selector pictures and text pages (selector.go, selector_text.go,
	// sidebar.go).
	Page, PreviousPage     int
	Reveal                 int
	SidebarTick            int
	TextPage               int
	TextTick, TextExitTick int
	OptionsPending         bool // F5 on a text page waits for its fade

	// ClosingText is the launcher's exit text shown after Esc in the
	// selector, when supplied (closing.go).
	ClosingText []string

	// Options (options.go).
	OptionsOrigin         Mode
	OptionRow, OptionTick int
	OptionsLeaving        bool
	optionEntry           settings.Config

	// The loaded table and its game (attract.go, play.go).
	Selected         int
	Factories        [4]Factory // nil: the table is not available
	Session          Session
	sessionSynced    bool // the session already advanced in this tick
	selectionOpen    bool
	selectionDelay   int
	gameOverTimeline *presentation.Timeline

	// Pause and the quit question (pause.go).
	ReturnMode Mode
	PauseDelay int

	// MusicPicks counts M presses; MusicMode is the mode the last one picked
	// (the engine shows its name). See music.go.
	MusicPicks int
	MusicMode  music.Mode

	// ViewPicks counts V presses (the engine shows the view's name);
	// lastScroll is the scroll mode V returns to. See view.go.
	ViewPicks   int
	lastScroll  settings.ScrollMode
	scrollKnown bool
	turnScrolls bool // the view before the picture was turned scrolls; turn.go

	// HeadphonesPicks counts H presses, likewise. See headphones.go.
	HeadphonesPicks int

	// Original cheats typed in attract (cheats.go).
	cheatDecoder                     gameplay.CheatDecoder
	cheatTimeline                    *presentation.CheatTimeline
	cheatTiltDisabled, cheatFastBall bool
	cheatBalls                       int

	// High scores and their entry (scores.go, score_entry.go).
	Scores           [4]Scores
	Store            Store
	Final            tablelogic.Decimal
	Rank             int
	Entry            [3]byte
	Entered          int
	sourceScoreStage int // 1: SPINTSEL/get/read/wait; 2: source completion tasks.
	entrySetup       bool
	scoreQueue       []tablelogic.Decimal
	scorePlayer      int
	highscorePlayed  bool
}

func New(store Store, factory Factory) (*Model, error) {
	var defaults [4]Scores
	for i := range defaults {
		defaults[i] = Defaults(i + 1)
	}
	return newWithDefaults(store, factory, defaults)
}

func newWithDefaults(store Store, factory Factory, defaults [4]Scores) (*Model, error) {
	m := &Model{Mode: Startup, Settings: settings.Defaults(), Selected: 1, Store: store, Factories: [4]Factory{factory}, Counter: 540, Rank: -1}
	for i := range m.Scores {
		var e error
		if store == nil {
			m.Scores[i] = defaults[i]
		} else {
			m.Scores[i], e = store.Load(i + 1)
		}
		if e != nil {
			return nil, e
		}
	}
	return m, nil
}

// INTRO synca uses 60 Hz presentation; Party Land retains PF4.5's 71 Hz sync.
func (m *Model) Hz() int {
	if m.Mode >= TableAttract && m.Mode < Quit {
		return 71
	}
	return 60
}

func (m *Model) Suspended() bool { return m.Mode == Paused || m.Mode == QuitQuestion }
func (m *Model) Update(in Input) error {
	m.Tick++
	m.sessionSynced = false
	if in.Close {
		m.saveSettings()
		m.Mode = Quit
		m.End = ProgramQuit
		return nil
	}
	// Host focus loss is a pause request, never a toggle. It takes precedence
	// over queued makes/releases and ignores PauseDelay from a recent resume.
	if in.FocusLost {
		if m.Mode == Playing {
			m.Mode = Paused
		}
		return nil
	}
	// READ_KEYBOARD observes CLOSE1's ADDPLAYERS write before accepting F1..F8.
	if m.Mode == Playing {
		if g, ok := m.Session.(playerSelector); ok && !g.PlayerSelectionReady() {
			m.selectionOpen = false
		}
	}
	if m.sourceScoreStage == 1 {
		if d, ok := m.Session.(matrixOwner); ok {
			d.MatrixDisplay().Flash()
		}
		if m.Mode == Initials && m.entrySetup {
			// GET_IT_FROM_KEYBOARD inserts the row and clears SCAN_CODE.
			m.entrySetup = false
			return nil
		}
	}
	if consumed, err := m.handleKeys(in.Keys); consumed || err != nil {
		return err
	}
	switch m.Mode {
	case Startup:
		m.IntroClock++
		m.advanceStartup()
	case Selector:
		m.tickSelector()
	case SelectorText:
		m.tickSelectorText()
	case Options:
		m.tickOptions()
	case Playing:
		return m.tickPlaying(in)
	case GameEnd:
		return m.tickGameEnd()
	case TableAttract:
		m.tickAttract()
	case EntryWait:
		m.tickEntryWait()
	}
	return nil
}

func (m Mode) String() string {
	names := [...]string{"startup", "selector", "selector text", "options", "table attract", "playing", "paused", "quit question", "game over", "initials", "entry wait", "quit", "closing"}
	if int(m) >= len(names) {
		return "unknown"
	}
	return names[m]
}
