//go:build demodev

package main

/*
#include <stdint.h>
*/
import "C"
import (
	"pinballfantasies/internal/engine"
	"pinballfantasies/internal/frontend"
	"unsafe"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
)

//export pf_engine_create_demo
func pf_engine_create_demo(demo, canonical, log *C.char, ns C.int64_t, message *C.char, capacity C.uint32_t) C.uint64_t {
	hostabi.Message(unsafe.Pointer(message), uint32(capacity), "")
	if demo == nil || canonical == nil || log == nil || ns < 0 {
		return 0
	}
	rt, err := frontend.LoadExperimentalDemo(C.GoString(demo), C.GoString(canonical), C.GoString(log))
	if err != nil {
		hostabi.Message(unsafe.Pointer(message), uint32(capacity), err.Error())
		return 0
	}
	return C.uint64_t(hostabi.Add(engine.Core{Engine: engine.New(rt, int64(ns))}))
}

//export pf_engine_demo_diagnostic
func pf_engine_demo_diagnostic(h C.uint64_t, message *C.char, capacity C.uint32_t) C.int32_t {
	ok := hostabi.With(uint64(h), func(c hostabi.Core) {
		hostabi.Message(unsafe.Pointer(message), uint32(capacity), c.(engine.Core).Diagnostic())
	})
	if !ok {
		return -1
	}
	return 0
}
