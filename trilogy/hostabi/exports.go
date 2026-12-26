package hostabi

/*
#include "abi.h"
#include <stdlib.h>
#include <string.h>
static void pf_deliver(pf_pcm_sink sink, void *ctx, const uint8_t *p, uint32_t n) {
 if (sink) sink(ctx,p,n);
}
*/
import "C"
import (
	"errors"
	"image"
	"sync"
	"unsafe"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/original"
)

type instance struct {
	mu       sync.Mutex
	core     Core
	frame    unsafe.Pointer
	capacity int
}

var registry = struct {
	sync.Mutex
	next      uint64
	instances map[uint64]*instance
}{instances: make(map[uint64]*instance)}

// Add registers a running core and returns its handle, for games that
// export their own extra constructors (such as a demo build).
func Add(c Core) uint64 {
	registry.Lock()
	defer registry.Unlock()
	registry.next++
	h := registry.next
	registry.instances[h] = &instance{core: c}
	return h
}

// With runs f on the core of handle h, serialized with the ABI calls.
// It reports false for an unknown, closed or busy handle.
func With(h uint64, f func(Core)) bool {
	return invoke(C.uint64_t(h), func(i *instance) C.int32_t { f(i.core); return C.PF_OK }) == C.PF_OK
}

// Message writes s into a host's bounded message buffer.
func Message(message unsafe.Pointer, capacity uint32, s string) {
	if message != nil && capacity > 0 {
		b := unsafe.Slice((*byte)(message), int(capacity))
		n := copy(b[:len(b)-1], s)
		b[n] = 0
	}
}

func invoke(handle C.uint64_t, f func(*instance) C.int32_t) C.int32_t {
	registry.Lock()
	i := registry.instances[uint64(handle)]
	registry.Unlock()
	if i == nil {
		return C.PF_INVALID
	}
	if !i.mu.TryLock() {
		return C.PF_BUSY
	}
	defer i.mu.Unlock()
	if i.core == nil {
		return C.PF_INVALID
	}
	return f(i)
}
func result(err error) C.int32_t {
	if err != nil {
		return C.PF_ERROR
	}
	return C.PF_OK
}

//export pf_engine_abi_version
func pf_engine_abi_version() C.int32_t { return C.PF_ABI_VERSION }

//export pf_engine_create
func pf_engine_create(data, state *C.char, ns C.int64_t, message *C.char, capacity C.uint32_t) C.uint64_t {
	Message(unsafe.Pointer(message), uint32(capacity), "")
	if data == nil || state == nil {
		return 0
	}
	if loader == nil {
		Message(unsafe.Pointer(message), uint32(capacity), errors.New("no game registered").Error())
		return 0
	}
	c, err := loader(C.GoString(data), C.GoString(state), int64(ns))
	if err != nil {
		Message(unsafe.Pointer(message), uint32(capacity), err.Error())
		return 0
	}
	return C.uint64_t(Add(c))
}

//export pf_find_original
func pf_find_original(chosen, temp, out *C.char, capacity C.uint32_t) C.int32_t {
	reply := func(s string, code C.int32_t) C.int32_t {
		if len(s) >= int(capacity) && code == C.PF_OK {
			s, code = "the folder's path is too long", C.PF_ERROR
		}
		Message(unsafe.Pointer(out), uint32(capacity), s)
		return code
	}
	if chosen == nil || temp == nil || hasOriginal == nil {
		return reply("", C.PF_INVALID)
	}
	// The host owns temp and removes it with what was unpacked there.
	dir, _, err := original.Find(C.GoString(chosen), C.GoString(temp), hasOriginal)
	if err != nil {
		return reply(err.Error(), C.PF_ERROR)
	}
	return reply(dir, C.PF_OK)
}

//export pf_import
func pf_import(chosen, root, out *C.char, capacity C.uint32_t) C.int32_t {
	if root == nil || out == nil || importer == nil {
		return C.PF_INVALID
	}
	source := ""
	if chosen != nil {
		source = C.GoString(chosen)
	}
	dir, err := importer(source, C.GoString(root))
	if err == nil && len(dir) >= int(capacity) {
		err = errors.New("the folder's path is too long")
	}
	if err != nil {
		Message(unsafe.Pointer(out), uint32(capacity), err.Error())
		return C.PF_ERROR
	}
	Message(unsafe.Pointer(out), uint32(capacity), dir)
	return C.PF_OK
}

//export pf_engine_destroy
func pf_engine_destroy(h C.uint64_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t {
		err := i.core.Close()
		i.core = nil
		C.free(i.frame)
		i.frame = nil
		registry.Lock()
		delete(registry.instances, uint64(h))
		registry.Unlock()
		return result(err)
	})
}

//export pf_engine_suspend
func pf_engine_suspend(h C.uint64_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t { return result(i.core.Suspend()) })
}

//export pf_engine_resume
func pf_engine_resume(h C.uint64_t, ns C.int64_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t { return result(i.core.Resume(int64(ns))) })
}

//export pf_engine_set_action
func pf_engine_set_action(h C.uint64_t, a C.uint32_t, down C.int32_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t { return result(i.core.SetAction(uint32(a), down != 0)) })
}

//export pf_engine_key
func pf_engine_key(h C.uint64_t, k C.uint8_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t { i.core.Key(uint8(k)); return C.PF_OK })
}

//export pf_engine_release
func pf_engine_release(h C.uint64_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t { i.core.Release(); return C.PF_OK })
}

//export pf_engine_gamepad
func pf_engine_gamepad(h C.uint64_t, kind, a, b C.int32_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t { return result(i.core.Gamepad(int(kind), int(a), int(b))) })
}

//export pf_engine_mouse_delta
func pf_engine_mouse_delta(h C.uint64_t, dx, dy C.int32_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t {
		MouseDelta(i.core, int32(dx), int32(dy))
		return C.PF_OK
	})
}

//export pf_engine_pointer
func pf_engine_pointer(h C.uint64_t, phase, x, y C.int32_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t {
		Pointer(i.core, int32(phase), int32(x), int32(y))
		return C.PF_OK
	})
}

//export pf_engine_plunger_delta
func pf_engine_plunger_delta(h C.uint64_t, d C.int32_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t { i.core.PlungerDelta(int32(d)); return C.PF_OK })
}

//export pf_engine_plunger_target
func pf_engine_plunger_target(h C.uint64_t, target C.int32_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t { i.core.PlungerTarget(int32(target)); return C.PF_OK })
}

//export pf_engine_plunger_fire
func pf_engine_plunger_fire(h C.uint64_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t { i.core.PlungerFire(); return C.PF_OK })
}

//export pf_engine_advance
func pf_engine_advance(h C.uint64_t, ns C.int64_t, sink C.pf_pcm_sink, ctx unsafe.Pointer) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t {
		return result(i.core.Advance(int64(ns), func(p []byte) error {
			if len(p) > 0 {
				C.pf_deliver(sink, ctx, (*C.uint8_t)(unsafe.Pointer(&p[0])), C.uint32_t(len(p)))
			}
			return nil
		}))
	})
}

//export pf_engine_frame
func pf_engine_frame(h C.uint64_t, p **C.uint8_t, w, height, stride *C.int32_t) C.int32_t {
	if p == nil || w == nil || height == nil || stride == nil {
		return C.PF_INVALID
	}
	return invoke(h, func(i *instance) C.int32_t {
		return i.copyFrame(i.core.Frame(), p, w, height, stride)
	})
}

//export pf_engine_set_crt_support
func pf_engine_set_crt_support(h C.uint64_t, supported C.int32_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t {
		i.core.SetCRTSupport(supported != 0)
		return C.PF_OK
	})
}

//export pf_engine_set_turn_support
func pf_engine_set_turn_support(h C.uint64_t, supported C.int32_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t {
		SetTurnSupport(i.core, supported != 0)
		return C.PF_OK
	})
}

func (i *instance) copyFrame(frame *image.RGBA, p **C.uint8_t, w, h, stride *C.int32_t) C.int32_t {
	n := len(frame.Pix)
	if n > i.capacity {
		buf := C.realloc(i.frame, C.size_t(n))
		if buf == nil {
			return C.PF_ERROR
		}
		i.frame = buf
		i.capacity = n
	}
	if n > 0 {
		C.memcpy(i.frame, unsafe.Pointer(&frame.Pix[0]), C.size_t(n))
	}
	*p = (*C.uint8_t)(i.frame)
	*w, *h = C.int32_t(frame.Rect.Dx()), C.int32_t(frame.Rect.Dy())
	*stride = C.int32_t(frame.Stride)
	return C.PF_OK
}

//export pf_engine_state
func pf_engine_state(h C.uint64_t, tick *C.uint64_t, mode, table, flags *C.uint32_t) C.int32_t {
	if tick == nil || mode == nil || table == nil || flags == nil {
		return C.PF_INVALID
	}
	return invoke(h, func(i *instance) C.int32_t {
		s := i.core.State()
		*tick = C.uint64_t(s.Tick)
		*mode = C.uint32_t(s.Mode)
		*table = C.uint32_t(s.Table)
		*flags = 0
		if s.Suspended {
			*flags |= 1
		}
		if s.Done {
			*flags |= 2
		}
		if s.MouseActive {
			*flags |= 4
		}
		if s.Gamepad {
			*flags |= 8
		}
		if s.Pointer {
			*flags |= C.PF_STATE_POINTER
		}
		if s.CRT != 0 {
			*flags |= C.PF_STATE_CRT | C.uint32_t(s.CRT&3)<<5
		}
		*flags |= C.uint32_t(TurnOf(i.core)) << 8
		return C.PF_OK
	})
}

//export pf_engine_set_presentation
func pf_engine_set_presentation(h C.uint64_t, full C.int32_t) C.int32_t {
	if full != 0 && full != 1 {
		return C.PF_INVALID
	}
	return invoke(h, func(i *instance) C.int32_t { i.core.SetPresentation(full == 1); return C.PF_OK })
}
