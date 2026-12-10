//go:build linux || windows

package desktop

import (
	"encoding/binary"
	"image"
	"image/color"
	"math"
	"time"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
)

// stubCore is a game for host tests: a 70 Hz tick, a 440 Hz tone and a
// record of what the host handed it.
type stubCore struct {
	start             time.Time
	frame             *image.RGBA
	mode              uint32
	tick              uint64
	next, last        int64
	sample            int
	suspended, closed bool
	suspends, resumes int
	keys              []uint8
	actions           map[uint32]bool
}

func newStubCore() *stubCore {
	c := &stubCore{start: time.Now(), frame: image.NewRGBA(image.Rect(0, 0, 320, 240)), actions: map[uint32]bool{}}
	for i := range c.frame.Pix {
		c.frame.Pix[i] = 0xFF
	}
	return c
}

func (c *stubCore) clock() int64 { return int64(time.Since(c.start)) }

const stubTick = int64(time.Second / 70)

func (c *stubCore) Close() error   { c.closed = true; return nil }
func (c *stubCore) Suspend() error { c.suspended = true; c.suspends++; return nil }
func (c *stubCore) Resume(ns int64) error {
	if c.suspended {
		c.suspended = false
		c.resumes++
		c.next, c.last = ns, ns
	}
	return nil
}
func (c *stubCore) SetAction(a uint32, down bool) error { c.actions[a] = down; return nil }
func (c *stubCore) Key(code uint8)                      { c.keys = append(c.keys, code) }
func (c *stubCore) Release()                            {}
func (c *stubCore) Gamepad(kind, a, b int) error        { return nil }
func (c *stubCore) PlungerDelta(int32)                  {}
func (c *stubCore) PlungerTarget(int32)                 {}
func (c *stubCore) PlungerFire()                        {}
func (c *stubCore) SetCRTSupport(bool)                  {}
func (c *stubCore) SetPresentation(bool)                {}
func (c *stubCore) Next() int64                         { return c.next }

func (c *stubCore) Advance(ns int64, pcm func([]byte) error) error {
	if c.suspended {
		return nil
	}
	for c.next <= ns {
		c.tick++
		c.next += stubTick
		c.frame.Set(int(c.tick%320), 120, color.RGBA{A: 0xFF})
	}
	frames := int((ns - c.last) * rate / int64(time.Second))
	if frames <= 0 {
		return nil
	}
	c.last += int64(frames) * int64(time.Second) / rate
	b := make([]byte, frames*bytesPerFrame)
	for i := 0; i < frames; i++ {
		v := uint16(int16(6000 * math.Sin(2*math.Pi*440*float64(c.sample)/rate)))
		binary.LittleEndian.PutUint16(b[i*4:], v)
		binary.LittleEndian.PutUint16(b[i*4+2:], v)
		c.sample++
	}
	return pcm(b)
}

func (c *stubCore) Frame() *image.RGBA { return c.frame }

func (c *stubCore) State() hostabi.State {
	return hostabi.State{Tick: c.tick, Mode: c.mode, Suspended: c.suspended}
}
