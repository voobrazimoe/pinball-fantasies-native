package modplayer

import (
	"reflect"
	"testing"
)

// A silent player must end in exactly the state the mixing loop leaves,
// including looped and one-shot samples, runtime effects and odd chunk sizes.
func TestSilentRenderKeepsPlayerState(t *testing.T) {
	m := testModule()
	loud, quiet := New(m), New(m)
	sizes := []int{1, 677, 960, 3, 676, 2000, 41, 676}
	for step := 0; step < 400; step++ {
		n := sizes[step%len(sizes)]
		if step%37 == 5 {
			loud.Trigger(1, 2, 13, 40)
			quiet.Trigger(1, 2, 13, 40)
		}
		if step%53 == 7 {
			loud.SoundEffect(Effect{Sample: 1, Note: 25})
			quiet.SoundEffect(Effect{Sample: 1, Note: 25})
		}
		loud.Render(n)
		Silence(true)
		out := quiet.Render(n)
		Silence(false)
		if len(out) != n*BytesPerFrame {
			t.Fatal("silent length", len(out))
		}
		if !reflect.DeepEqual(loud, quiet) {
			t.Fatalf("step %d: silent player diverged\\nloud  %+v\\nquiet %+v", step, loud.Voices, quiet.Voices)
		}
	}
}

// testModule has a looped and a one-shot sample and a pattern that retriggers,
// slides and vibratos them.
func testModule() *Module {
	m := &Module{Orders: []int{0, 0}, Patterns: make([][64][4]Note, 1), Length: 2}
	loop := make([]int8, 3000)
	shot := make([]int8, 1700)
	for i := range loop {
		loop[i] = int8(i * 7)
	}
	for i := range shot {
		shot[i] = int8(i * 3)
	}
	m.Samples[0] = Sample{PCM: loop, Volume: 64, LoopStart: 1000, LoopLength: 1999}
	m.Samples[1] = Sample{PCM: shot, Volume: 50, Fine: 3}
	for row := 0; row < 64; row += 4 {
		m.Patterns[0][row][0] = Note{Sample: 1, Period: periods[row%len(periods)]}
		m.Patterns[0][row][1] = Note{Sample: 2, Period: periods[(row/2)%len(periods)], Effect: 4, Param: 0x46}
		if row%8 == 0 {
			m.Patterns[0][row+1][2] = Note{Sample: 2, Period: 214, Effect: 3, Param: 8}
		}
	}
	return m
}
