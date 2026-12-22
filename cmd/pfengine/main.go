// Package main builds the Pinball Fantasies engine with -buildmode=c-archive
// or c-shared. The ABI (trilogy/hostabi/abi.h) is shared with the other
// games of the trilogy; this package only plugs the Fantasies engine in.
package main

import (
	"pinballfantasies/internal/engine"
	"pinballfantasies/internal/frontend"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
)

func init() {
	hostabi.RegisterOriginal(frontend.HasFullGame)
	hostabi.Register(func(data, state string, ns int64) (hostabi.Core, error) {
		e, err := engine.Load(data, state, ns)
		if err != nil {
			return nil, err
		}
		return engine.Core{Engine: e}, nil
	})
}

func main() {}
