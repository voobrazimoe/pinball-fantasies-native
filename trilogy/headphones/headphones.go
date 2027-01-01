// Package headphones softens the hard Amiga stereo for headphones. There a
// voice sounds in one ear only, which never happens with loudspeakers: each
// ear hears both of them, the far one without its highs, for which the head is
// in the way.
package headphones

import (
	"encoding/binary"
	"math"
)

const (
	rate   = 48000
	cutoff = 700 // Hz; below it the head lets sound through
	far    = 4.5 // dB that the far ear hears less than the near one, in the lows

	fade = rate / 200 // frames from off to on and back, 5 ms, without a click
)

var (
	// smoothing is the step of the one-pole low-pass at cutoff.
	smoothing = 1 - math.Exp(-2*math.Pi*cutoff/rate)
	// narrowing is how much of the lows' difference between the sides goes, so
	// that a sound on one side comes out far dB louder there than on the other.
	narrowing = 2 / (1 + math.Pow(10, far/20))
)

// Mixer gives each side the lows of the other while On is set. What both sides
// have in common stays as it is, so the sound gets neither louder nor duller.
// The zero value is ready and off.
type Mixer struct {
	On bool

	level int     // 0, off, to fade
	lows  float64 // of half the difference between left and right
}

// Process changes 48 kHz stereo int16 PCM in place. While it is off it leaves
// every byte alone.
func (m *Mixer) Process(pcm []byte) {
	for ; len(pcm) >= 4; pcm = pcm[4:] {
		switch {
		case m.On && m.level < fade:
			m.level++
		case !m.On && m.level > 0:
			m.level--
		}
		if m.level == 0 {
			m.lows = 0
			return
		}
		left := float64(int16(binary.LittleEndian.Uint16(pcm)))
		right := float64(int16(binary.LittleEndian.Uint16(pcm[2:])))
		m.lows += smoothing * ((left-right)/2 - m.lows)
		if math.Abs(m.lows) < 1e-6 {
			m.lows = 0 // not ever smaller, which is slow to compute
		}
		shift := m.lows * narrowing * float64(m.level) / fade
		put(pcm, left-shift)
		put(pcm[2:], right+shift)
	}
}

func put(to []byte, v float64) {
	v = math.Round(max(math.MinInt16, min(v, math.MaxInt16)))
	binary.LittleEndian.PutUint16(to, uint16(int16(v)))
}
