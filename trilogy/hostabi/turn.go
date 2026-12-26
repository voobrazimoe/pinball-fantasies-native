package hostabi

// Turn is how the host turns the picture for a monitor that stands on its
// side while the system still shows a wide desktop.
type Turn uint32

const (
	TurnNone  Turn = iota
	TurnRight      // the picture's top is at the right edge of the output
	TurnLeft       // and at the left edge
)

// turns are the names in settings files, and labels those on the screen.
var (
	turns  = [...]string{"off", "right", "left"}
	labels = [...]string{"OFF", "90 RIGHT", "90 LEFT"}
)

func (t Turn) String() string { return turns[t] }

// Label is the name that an options screen shows.
func (t Turn) Label() string { return labels[t] }

// Next is the choice after t on an options screen.
func (t Turn) Next() Turn { return (t + 1) % Turn(len(turns)) }

// ParseTurn reads a String; anything else is TurnNone.
func ParseTurn(name string) Turn {
	for i, s := range turns {
		if s == name {
			return Turn(i)
		}
	}
	return TurnNone
}

// Turner is a Core with a setting for it. The setting is hidden until the
// host says that it can turn the picture.
type Turner interface {
	SetTurnSupport(supported bool)
	Turn() Turn
	// SetTurn changes the setting as the player would. A program around the
	// game uses it to keep one setting for all; Turn may follow a tick later.
	SetTurn(turn Turn)
}

// SetTurnSupport tells a Core with the setting whether the host turns.
func SetTurnSupport(core Core, supported bool) {
	if t, ok := core.(Turner); ok {
		t.SetTurnSupport(supported)
	}
}

// SetTurn changes the setting of a Core that has it.
func SetTurn(core Core, turn Turn) {
	if t, ok := core.(Turner); ok {
		t.SetTurn(turn)
	}
}

// TurnOf is TurnNone for a Core without the setting.
func TurnOf(core Core) Turn {
	if t, ok := core.(Turner); ok {
		if turn := t.Turn(); turn <= TurnLeft {
			return turn
		}
	}
	return TurnNone
}
