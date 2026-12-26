package hostabi

// Turn is how the host turns the picture for a monitor that stands on its
// side while the system still shows a wide desktop.
type Turn uint32

const (
	TurnNone  Turn = iota
	TurnRight      // the picture's top is at the right edge of the output
	TurnLeft       // and at the left edge
)

// Turner is a Core with a setting for it. The setting is hidden until the
// host says that it can turn the picture.
type Turner interface {
	SetTurnSupport(supported bool)
	Turn() Turn
}

// SetTurnSupport tells a Core with the setting whether the host turns.
func SetTurnSupport(core Core, supported bool) {
	if t, ok := core.(Turner); ok {
		t.SetTurnSupport(supported)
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
