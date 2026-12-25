package engine

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"runtime"
	"sort"
	"unsafe"
)

// stateHash digests everything reachable from v: a restored game must reach
// exactly the state the suspended one had. Functions count by name, shared
// pointers by the order they were first reached, so two runs of one build
// agree and a changed build is caught.
func stateHash(v any) []byte {
	w := hasher{seen: make(map[seenKey]uint64)}
	w.walk(reflect.ValueOf(v))
	return w.Sum(nil)
}

// notGame fields do not count. Most are output buffers and drawing caches,
// which frames and sound fill in, never the game: a silent replay that draws
// nothing leaves them behind, and the next frame or tick brings them up to
// date.
// The stores only say in which folders things are kept: the bundled demo is
// unpacked to a new one at each start.
var notGame = map[string]bool{
	"AudioPCM":                     true, // each tick's sound
	"physics.Game.indices":         true, // playfield pixels, flippers drawn lazily
	"physics.Game.graphicsFrame":   true, // the flipper frames drawn into indices
	"frontend.Model.Store":         true,
	"frontend.Model.SettingsStore": true,
}

type seenKey struct {
	p uintptr
	t reflect.Type
}

type hasher struct {
	seen map[seenKey]uint64
	buf  [binary.MaxVarintLen64]byte
	sha  interface {
		Write([]byte) (int, error)
		Sum([]byte) []byte
	}
}

func (w *hasher) Write(b []byte) {
	if w.sha == nil {
		w.sha = sha256.New()
	}
	w.sha.Write(b)
}
func (w *hasher) Sum(b []byte) []byte {
	if w.sha == nil {
		w.sha = sha256.New()
	}
	return w.sha.Sum(b)
}
func (w *hasher) u(n uint64) { w.Write(binary.AppendUvarint(w.buf[:0], n)) }

func basic(k reflect.Kind) bool {
	switch k {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64:
		return true
	}
	return false
}

func (w *hasher) walk(v reflect.Value) {
	switch v.Kind() {
	case reflect.Invalid:
		w.u(0)
	case reflect.Bool:
		if v.Bool() {
			w.u(1)
		} else {
			w.u(0)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		w.u(uint64(v.Int()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		w.u(v.Uint())
	case reflect.Float32, reflect.Float64:
		w.u(math.Float64bits(v.Float()))
	case reflect.Complex64, reflect.Complex128:
		c := v.Complex()
		w.u(math.Float64bits(real(c)))
		w.u(math.Float64bits(imag(c)))
	case reflect.String:
		w.u(uint64(v.Len()))
		w.Write([]byte(v.String()))
	case reflect.Slice:
		if v.IsNil() {
			w.u(0)
			return
		}
		w.u(uint64(v.Len()) + 1)
		if e := v.Type().Elem(); basic(e.Kind()) && v.Len() > 0 {
			w.Write(unsafe.Slice((*byte)(v.UnsafePointer()), v.Len()*int(e.Size())))
			return
		}
		for i := 0; i < v.Len(); i++ {
			w.walk(v.Index(i))
		}
	case reflect.Array:
		w.u(uint64(v.Len()))
		if e := v.Type().Elem(); basic(e.Kind()) && v.CanAddr() && v.Len() > 0 {
			w.Write(unsafe.Slice((*byte)(unsafe.Pointer(v.UnsafeAddr())), v.Len()*int(e.Size())))
			return
		}
		for i := 0; i < v.Len(); i++ {
			w.walk(v.Index(i))
		}
	case reflect.Struct:
		t := v.Type()
		for i := 0; i < v.NumField(); i++ {
			if f := t.Field(i); !notGame[f.Name] && !notGame[t.String()+"."+f.Name] {
				w.walk(v.Field(i))
			}
		}
	case reflect.Pointer:
		if v.IsNil() {
			w.u(0)
			return
		}
		k := seenKey{v.Pointer(), v.Type()}
		if n, ok := w.seen[k]; ok {
			w.u(1)
			w.u(n)
			return
		}
		w.seen[k] = uint64(len(w.seen))
		w.u(2)
		w.walk(v.Elem())
	case reflect.Interface:
		if v.IsNil() {
			w.u(0)
			return
		}
		t := v.Elem().Type().String()
		w.u(uint64(len(t)) + 1)
		w.Write([]byte(t))
		w.walk(v.Elem())
	case reflect.Map:
		if v.IsNil() {
			w.u(0)
			return
		}
		w.u(uint64(v.Len()) + 1)
		keys := v.MapKeys()
		sort.Slice(keys, func(i, j int) bool { return fmt.Sprint(keys[i]) < fmt.Sprint(keys[j]) })
		for _, k := range keys {
			w.walk(k)
			w.walk(v.MapIndex(k))
		}
	case reflect.Func:
		if v.IsNil() {
			w.u(0)
			return
		}
		name := ""
		if f := runtime.FuncForPC(v.Pointer()); f != nil {
			name = f.Name()
		}
		w.u(uint64(len(name)) + 1)
		w.Write([]byte(name))
	default: // channels and unsafe pointers carry no game state
		w.u(uint64(v.Kind()))
	}
}
