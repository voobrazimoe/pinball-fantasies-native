// Package diagnostics controls optional host chatter. It forwards to the
// shared trilogy package, so both see the same PF_DIAGNOSTICS switch.
package diagnostics

import d "github.com/voobrazimoe/pinball-fantasies-native/trilogy/diagnostics"

func Enabled() bool                     { return d.Enabled() }
func Printf(format string, args ...any) { d.Printf(format, args...) }
func Println(args ...any)               { d.Println(args...) }
