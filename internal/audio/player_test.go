package audio

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"pinballfantasies/internal/testinputs"
	"reflect"
	"strconv"
	"testing"
)

func module(t *testing.T) *Module {
	t.Helper()
	testinputs.Require(t, "../../TABLE1.MOD")
	b, e := os.ReadFile("../../TABLE1.MOD")
	if e != nil {
		t.Fatal(e)
	}
	m, e := Decode(b)
	if e != nil {
		t.Fatal(e)
	}
	return m
}
func TestModuleContent(t *testing.T) {
	var f struct {
		ModuleSHA256 string `json:"module_sha256"`
		Orders       []int
		Patterns     int
		Effects      map[string][]int
		Samples      []struct {
			Length, Fine, Volume int
			LoopStart            int `json:"loop_start"`
			LoopLength           int `json:"loop_length"`
			SHA256               string
		}
	}
	b, _ := os.ReadFile("../../analysis/pf5-audio-fixtures.json")
	if e := json.Unmarshal(b, &f); e != nil {
		t.Fatal(e)
	}
	m := module(t)
	if f.ModuleSHA256 != ModuleSHA256 || len(m.Patterns) != f.Patterns || !reflect.DeepEqual(m.Orders, f.Orders) {
		t.Fatal("module metadata")
	}
	found := map[string]map[int]bool{}
	for _, p := range m.Patterns {
		for _, r := range p {
			for _, n := range r {
				k := strconv.Itoa(n.Effect)
				if found[k] == nil {
					found[k] = map[int]bool{}
				}
				found[k][n.Param] = true
			}
		}
	}
	for k, v := range f.Effects {
		if len(found[k]) != len(v) {
			t.Fatalf("effect %s", k)
		}
		for _, p := range v {
			if !found[k][p] {
				t.Fatal(k, p)
			}
		}
	}
	for i, s := range m.Samples {
		want := f.Samples[i]
		raw := make([]byte, len(s.PCM))
		for j, v := range s.PCM {
			raw[j] = byte(v)
		}
		if len(s.PCM) != want.Length || s.Volume != want.Volume || s.Fine != want.Fine || s.LoopStart != want.LoopStart || s.LoopLength != want.LoopLength || fmt.Sprintf("%x", sha256.Sum256(raw)) != want.SHA256 {
			t.Fatalf("sample%d metadata/decode", i+1)
		}
	}
	if _, e := Decode(nil); e == nil {
		t.Fatal("unpinned input accepted")
	}
}
func TestAllCueTimingMatchesPF45(t *testing.T) {
	var f struct {
		Cues map[string]struct {
			TrackerTicks int `json:"tracker_ticks"`
			Next         int
		}
	}
	b, _ := os.ReadFile(testinputs.Generated(t, "reference_pf45.py", "TABLE1.MOD", "reference/original-dos-source/PLAND.ASM"))
	if e := json.Unmarshal(b, &f); e != nil {
		t.Fatal(e)
	}
	m := module(t)
	for order := 0; order < len(m.Orders); order++ {
		p := New(m)
		p.Force(order)
		cue := f.Cues[strconv.Itoa(order)]
		called := 0
		at := uint64(0)
		p.Jump = func(next int) int {
			called++
			at = p.Frames
			if next != cue.Next {
				t.Fatalf("order%d B target%d want%d", order, next, cue.Next)
			}
			return next
		}
		for tick := 0; tick < cue.TrackerTicks; tick++ {
			p.Render(Rate / 50)
			if tick < cue.TrackerTicks-1 && called != 0 {
				t.Fatalf("order%d early cue at tick%d", order, tick)
			}
		}
		if called != 1 || at != uint64(cue.TrackerTicks*Rate/50) {
			t.Fatalf("order%d cue=%d frame=%d", order, called, at)
		}
	}
}
func TestPCMAndMixer(t *testing.T) {
	m := module(t)
	p := New(m)
	p.Force(62)
	p.Render(1)
	if !Sound(p, "SBUMPER1") {
		t.Fatal("effect")
	}
	pcm := p.Render(900)
	var f struct {
		Hash string `json:"bumper900_sha256"`
	}
	b, _ := os.ReadFile("../../analysis/pf5-audio-fixtures.json")
	json.Unmarshal(b, &f)
	if fmt.Sprintf("%x", sha256.Sum256(pcm)) != f.Hash {
		t.Fatal("independent bumper PCM sequence", fmt.Sprintf("%x", sha256.Sum256(pcm)), f.Hash)
	}
	if Sound(p, "missing") {
		t.Fatal("unknown sound accepted")
	}
	// Two worst-case voices per output channel fit without wrapping.
	for _, value := range []int8{-128, 127} {
		synthetic := &Module{Orders: []int{0}, Patterns: make([][64][4]Note, 1)}
		synthetic.Samples[0] = Sample{PCM: []int8{value, value, value, value}, Volume: 64, LoopLength: 4}
		for c := 0; c < 4; c++ {
			synthetic.Patterns[0][0][c] = Note{Sample: 1, Period: 428}
		}
		q := New(synthetic)
		pcm := q.Render(1)
		for channel := 0; channel < Channels; channel++ {
			got := int16(binary.LittleEndian.Uint16(pcm[channel*2:]))
			if int(got) != int(value)*64*2 {
				t.Fatalf("channel%d mix wraps %d", channel, got)
			}
		}
	}
	// Chunking must not affect music, sample phase, row/tick or output bytes.
	a, c := New(m), New(m)
	a.Force(1)
	c.Force(1)
	want := a.Render(48000)
	var got []byte
	for i := 0; i < 71; i++ {
		got = append(got, c.Sync()...)
	}
	if !bytes.Equal(want, got) || !reflect.DeepEqual(a, c) {
		t.Fatal("render chunk nondeterminism")
	}
	for label := range Effects {
		q := New(m)
		q.Force(62)
		q.Render(1)
		Sound(q, label)
		r := New(m)
		r.Force(62)
		r.Render(1)
		Sound(r, label)
		if !bytes.Equal(q.Render(4800), r.Render(4800)) {
			t.Fatal("effect nondeterminism", label)
		}
	}
}

func TestEffectAndTrackerShareFourthVoice(t *testing.T) {
	m := module(t)
	p := New(m)
	p.Force(1)
	p.Render(1)
	before := p.Voices
	Sound(p, "SBUMPER1")
	if before[0] != p.Voices[0] || before[1] != p.Voices[1] || before[2] != p.Voices[2] {
		t.Fatal("effect interrupted music on another channel")
	}
	if sample, period, _ := p.VoiceState(3); sample != 24 || period != 202 {
		t.Fatal("source effect channel/pitch")
	}
	Sound(p, "SKICKER")
	if sample, _, phase := p.VoiceState(3); sample != 29 || phase != 0 {
		t.Fatal("ordinary effects must replace, not queue")
	}
	// A later music note reclaims the same voice, rather than leaving an extra lane.
	m2 := &Module{Orders: []int{0}, Patterns: make([][64][4]Note, 1), Samples: m.Samples}
	m2.Patterns[0][0][0] = Note{Effect: 15, Param: 1}
	m2.Patterns[0][1][3] = Note{Sample: 1, Period: 428}
	q := New(m2)
	q.Render(1)
	Sound(q, "SBUMPER1")
	q.Render(959)
	if sample, _, phase := q.VoiceState(3); sample != 1 || phase != 0 {
		t.Fatal("tracker did not reclaim effect channel")
	}
}
