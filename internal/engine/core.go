package engine

import "github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"

// Core adapts Engine to the shared trilogy host interface.
type Core struct{ *Engine }

func (c Core) SetAction(a uint32, down bool) error {
	return c.Engine.SetAction(Action(a), down)
}

func (c Core) State() hostabi.State {
	s := c.Engine.State()
	return hostabi.State{Tick: s.Tick, Mode: s.Mode, Table: s.Table, Suspended: s.Suspended, Done: s.Done, MouseActive: s.MouseActive, Gamepad: s.Gamepad, CRT: uint32(s.CRT)}
}
