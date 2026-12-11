// Package music is the trilogy's M key: it cycles what the game's music
// module may play. The games' effects always play.
package music

// Mode is what of the music plays.
type Mode int

const (
	// All plays the background music and the jingles, as the originals do.
	All Mode = iota
	// Jingles mutes the background music; jingles (events, ball lost,
	// game over...) still play.
	Jingles
	// Effects mutes all music; only the game's sound effects play.
	Effects
)

// Next is the mode M switches to.
func (m Mode) Next() Mode { return (m + 1) % 3 }

// Background tells whether the background music plays.
func (m Mode) Background() bool { return m == All }

// JinglesOn tells whether jingles play.
func (m Mode) JinglesOn() bool { return m != Effects }

// Notice is the text shown when M picks the mode.
func (m Mode) Notice() string {
	switch m {
	case Jingles:
		return "JINGLES AND EFFECTS"
	case Effects:
		return "EFFECTS ONLY"
	}
	return "MUSIC AND JINGLES"
}

// String is the mode's settings.ini value.
func (m Mode) String() string {
	switch m {
	case Jingles:
		return "jingles"
	case Effects:
		return "off"
	}
	return "on"
}

// Parse reads a settings.ini value: on, jingles or off.
func Parse(s string) (Mode, bool) {
	switch s {
	case "on":
		return All, true
	case "jingles":
		return Jingles, true
	case "off":
		return Effects, true
	}
	return All, false
}
