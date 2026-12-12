package modplayer

import (
	"encoding/binary"
	"testing"
)

func TestRowTicksEffectsAndBreak(t *testing.T) {
	m := &Module{Orders: []int{0, 1}, Patterns: make([][64][4]Note, 2)}
	m.Patterns[0][0][0] = Note{Effect: 15, Param: 3}
	m.Patterns[0][1][0] = Note{Effect: 13, Param: 0x12}
	m.Patterns[1][12][0] = Note{Effect: 15, Param: 2}
	p := New(m)
	p.Render(960)
	if p.Row != 0 || p.Tick != 1 || p.Speed != 3 {
		t.Fatal("F03", p)
	}
	p.Render(1920)
	if p.Row != 1 || p.Tick != 0 {
		t.Fatal("row", p)
	}
	p.Render(2880)
	if p.Order != 1 || p.Row != 12 || p.Tick != 0 || p.Speed != 2 {
		t.Fatal("D12", p)
	}
	p.Render(123)
	p.Force(0)
	if p.tickFrames != 0 || p.Tick != 0 || p.Row != 0 {
		t.Fatal("force convention")
	}
	// Reachable E92 / tone slide / vibrato+volume: ticks 1 onward only.
	v := &p.Voices[0]
	v.sample = 1
	v.period = 428
	v.pitch = 428
	v.volume = 32
	v.effect = 14
	v.param = 0x92
	v.phase = 100 << 32
	p.Tick = 2
	p.effects()
	if v.phase != 0 {
		t.Fatal("retrigger")
	}
	v.effect = 3
	v.target = 400
	v.porta = 4
	p.effects()
	if v.period != 424 {
		t.Fatal("portamento")
	}
	v.effect = 6
	v.vibSpeed = 1
	v.vibDepth = 4
	v.param = 1
	p.effects()
	if v.volume != 31 || v.vibPhase != 1 {
		t.Fatal("vibrato volume")
	}
}

func TestAmigaStereoRoutingAndClipping(t *testing.T) {
	m := &Module{Orders: []int{0}, Patterns: make([][64][4]Note, 1)}
	m.Samples[0] = Sample{PCM: []int8{100, -100, 50, -50}, LoopLength: 4}
	for voiceIndex := 0; voiceIndex < 4; voiceIndex++ {
		p := New(m)
		p.Render(1)
		p.Voices[voiceIndex] = voice{sample: 1, volume: 64, step: 1 << 31}
		pcm := p.Render(4)
		if len(pcm) != 4*BytesPerFrame || p.Voices[voiceIndex].phase != 2<<32 {
			t.Fatal("stereo changed frame count/sample phase")
		}
		for frame, value := range []int{6400, 0, -6400, -1600} {
			for channel := 0; channel < Channels; channel++ {
				want := 0
				if (channel == 0) == (voiceIndex == 0 || voiceIndex == 3) {
					want = value
				}
				got := int16(binary.LittleEndian.Uint16(pcm[frame*BytesPerFrame+channel*2:]))
				if int(got) != want {
					t.Fatalf("voice%d frame%d channel%d got%d want%d", voiceIndex, frame, channel, got, want)
				}
			}
		}
	}
	// Deliberately overdrive one side to verify saturation cannot wrap or affect
	// the other side. Normal module volume is bounded to 64.
	for clippedChannel := 0; clippedChannel < Channels; clippedChannel++ {
		for _, sign := range []int{-1, 1} {
			p := New(m)
			p.Render(1)
			p.Voices[clippedChannel] = voice{sample: 1, volume: sign * 400, step: 1 << 32}
			p.Voices[1-clippedChannel] = voice{sample: 1, volume: -sign * 10, step: 1 << 32}
			pcm := p.Render(1)
			clipped := int16(binary.LittleEndian.Uint16(pcm[clippedChannel*2:]))
			other := int16(binary.LittleEndian.Uint16(pcm[(1-clippedChannel)*2:]))
			want := 32767
			if sign < 0 {
				want = -32768
			}
			if int(clipped) != want || int(other) != -sign*1000 {
				t.Fatalf("channel%d independent clipping: got%d other%d", clippedChannel, clipped, other)
			}
		}
	}
}

func TestSampleLoopAndEnd(t *testing.T) {
	for _, loop := range []bool{false, true} {
		m := &Module{Orders: []int{0}, Patterns: make([][64][4]Note, 1)}
		m.Samples[0] = Sample{PCM: []int8{1, 2, 3, 4}, Volume: 64}
		if loop {
			m.Samples[0].LoopStart = 1
			m.Samples[0].LoopLength = 3
		}
		p := New(m)
		p.Render(1)
		p.Voices[0] = voice{sample: 1, volume: 64, step: 1 << 32}
		pcm := p.Render(10)
		for i := 0; i < 10; i++ {
			want := 0
			if i < 4 {
				want = i + 1
			} else if loop {
				want = 2 + (i-4)%3
			}
			got := int16(binary.LittleEndian.Uint16(pcm[BytesPerFrame*i:]))
			if int(got) != want*64 {
				t.Fatalf("loop=%v frame%d got%d want%d", loop, i, got, want*64)
			}
		}
	}
}

func TestRuntimeEffectsAreCentered(t *testing.T) {
	m := &Module{Orders: []int{0}, Patterns: make([][64][4]Note, 1)}
	m.Samples[0] = Sample{PCM: []int8{100, -100, 50, -50}, Volume: 64, LoopLength: 4}
	p := New(m)
	p.Render(1)
	p.SoundEffect(Effect{Sample: 1, Note: 12})
	step := p.Voices[3].step
	pcm := p.Render(100)
	audible := false
	for frame := 0; frame < 100; frame++ {
		left := int16(binary.LittleEndian.Uint16(pcm[frame*BytesPerFrame:]))
		right := int16(binary.LittleEndian.Uint16(pcm[frame*BytesPerFrame+2:]))
		if left != right {
			t.Fatal("effect is not centered", frame, left, right)
		}
		audible = audible || left != 0
	}
	if !audible || p.Voices[3].phase&0xffffffff != (100*step)&0xffffffff {
		t.Fatal("effect phase or sound changed")
	}
	// A tracker note reclaims the existing effect voice and its Amiga routing.
	m.Patterns[0][1][3] = Note{Sample: 1, Period: 428}
	p.Row = 1
	p.row()
	pcm = p.Render(1)
	if p.Voices[3].centered || binary.LittleEndian.Uint16(pcm) == 0 || binary.LittleEndian.Uint16(pcm[2:]) != 0 {
		t.Fatal("tracker did not restore voice3 left routing")
	}
}

func TestSongLengthWraps(t *testing.T) {
	m := &Module{Orders: []int{0, 0, 0, 0}, Patterns: make([][64][4]Note, 1), Length: 2}
	m.Patterns[0][0][0] = Note{Effect: 13} // break: next order at once
	p := New(m)
	p.Force(1)
	p.Render(Rate)
	if p.Order > 1 {
		t.Fatalf("order %d past song length 2", p.Order)
	}
	m.Length = 0
	q := New(m)
	q.Force(1)
	seen := map[int]bool{}
	for range 40 {
		q.Render(Rate / 10)
		seen[q.Order] = true
	}
	if !seen[3] {
		t.Fatalf("length 0 should play all 4 orders, saw %v", seen)
	}
}

// MusicOff silences tracker notes and keeps game effects.
func TestMusicOffKeepsEffects(t *testing.T) {
	m := &Module{Orders: []int{0}, Patterns: make([][64][4]Note, 1)}
	m.Samples[0] = Sample{PCM: []int8{100, -100, 50, -50}, Volume: 64, LoopLength: 4}
	for row := range m.Patterns[0] {
		m.Patterns[0][row][0] = Note{Sample: 1, Period: 428}
	}
	p := New(m)
	if pcm := p.Render(2000); silent(pcm) {
		t.Fatal("the test music is silent")
	}
	p.MusicOff = true
	if pcm := p.Render(2000); !silent(pcm) {
		t.Fatal("music plays with MusicOff")
	}
	p.Trigger(1, 1, 13, 64)
	if pcm := p.Render(500); silent(pcm) {
		t.Fatal("effect silenced with MusicOff")
	}
}

func silent(pcm []byte) bool {
	for _, b := range pcm {
		if b != 0 {
			return false
		}
	}
	return true
}

func TestTriggerPeriodUsesExactPitch(t *testing.T) {
	m := &Module{}
	m.Samples[0] = Sample{PCM: []int8{1, 2, 3}, Fine: 7, Volume: 64}
	p := New(m)
	p.TriggerPeriod(3, 1, 390, 64)
	v := p.Voices[3]
	hz := 3546895.0 / float64(390)
	if v.period != 390 || v.step != uint64(hz*4294967296/Rate) {
		t.Fatalf("got period %d and step %d", v.period, v.step)
	}
}
