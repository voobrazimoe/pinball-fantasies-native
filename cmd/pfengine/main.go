// Package main builds the Pinball Fantasies engine with -buildmode=c-archive
// or c-shared. The ABI (trilogy/hostabi/abi.h) is shared with the other
// games of the trilogy; this package only plugs the Fantasies engine in.
package main

import (
	"pinballfantasies/internal/engine"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
)

// core adapts engine.Engine to the shared ABI.
type core struct{ *engine.Engine }

func (c core) SetAction(a uint32, down bool) error {
	return c.Engine.SetAction(engine.Action(a), down)
}

func (c core) State() hostabi.State {
	s := c.Engine.State()
	return hostabi.State{Tick: s.Tick, Mode: s.Mode, Table: s.Table, Suspended: s.Suspended, Done: s.Done, MouseActive: s.MouseActive, Gamepad: s.Gamepad, CRT: uint32(s.CRT)}
}

func init() {
	hostabi.Register(func(data, state string, ns int64) (hostabi.Core, error) {
		e, err := engine.Load(data, state, ns)
		if err != nil {
			return nil, err
		}
		return core{e}, nil
	})
}

func main() {}
