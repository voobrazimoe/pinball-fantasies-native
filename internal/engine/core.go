package engine

import (
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"

	"pinballfantasies/internal/frontend"
)

// Core adapts Engine to the shared trilogy host interface.
type Core struct{ *Engine }

func (c Core) SetAction(a uint32, down bool) error {
	return c.Engine.SetAction(Action(a), down)
}

func (c Core) State() hostabi.State {
	s := c.Engine.State()
	return hostabi.State{Tick: s.Tick, Mode: s.Mode, Table: s.Table, Suspended: s.Suspended, Done: s.Done, MouseActive: s.MouseActive, Gamepad: s.Gamepad, CRT: uint32(s.CRT)}
}

var _ hostabi.Turner = Core{}

// SetTurnSupport tells the frontend whether the host can turn the picture.
// Without it the option is hidden and Turn reports none.
func (e *Engine) SetTurnSupport(supported bool) {
	e.runner.Runtime.Model.TurnAvailable = supported
}

func (e *Engine) Turn() hostabi.Turn { return e.runner.Runtime.Model.DisplayTurn() }

// SetTurn goes through the keys, so that a suspended game's replay has it.
func (e *Engine) SetTurn(turn hostabi.Turn) {
	var keys []frontend.Key
	for t := hostabi.Turn(e.runner.Runtime.Model.Settings.Turn); t != turn && len(keys) < 2; t = t.Next() {
		keys = append(keys, frontend.TurnSelect)
	}
	if len(keys) != 0 {
		e.runner.Submit(frontend.Input{Gameplay: e.controls(), Keys: keys})
	}
}
