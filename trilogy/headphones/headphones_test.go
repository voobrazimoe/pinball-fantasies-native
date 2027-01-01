package headphones

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

// tone is a second of a sine on each side.
func tone(hz, left, right float64) []byte {
	var pcm []byte
	for i := range rate {
		s := math.Sin(2 * math.Pi * hz * float64(i) / rate)
		pcm = binary.LittleEndian.AppendUint16(pcm, uint16(int16(math.Round(left*s))))
		pcm = binary.LittleEndian.AppendUint16(pcm, uint16(int16(math.Round(right*s))))
	}
	return pcm
}

// levels are the loudness of both sides in the second half of pcm.
func levels(pcm []byte) (left, right float64) {
	var sum [2]float64
	half := pcm[len(pcm)/2:]
	for i := 0; i < len(half); i += 2 {
		v := float64(int16(binary.LittleEndian.Uint16(half[i:])))
		sum[i/2&1] += v * v
	}
	n := float64(len(half) / 4)
	return math.Sqrt(2 * sum[0] / n), math.Sqrt(2 * sum[1] / n)
}

func TestOffLeavesTheSoundAlone(t *testing.T) {
	pcm := tone(440, 12000, -3000)
	want := bytes.Clone(pcm)
	var m Mixer
	m.Process(pcm)
	if !bytes.Equal(pcm, want) {
		t.Fatal("changed while off")
	}
	m.On = true
	m.Process(bytes.Clone(pcm))
	m.On = false
	m.Process(pcm) // fades out
	if bytes.Equal(pcm[:4*fade], want[:4*fade]) || !bytes.Equal(pcm[4*fade:], want[4*fade:]) {
		t.Fatal("does not go back to the plain sound")
	}
}

func TestBothSidesAlikeStayAsTheyAre(t *testing.T) {
	pcm := tone(440, 30000, 30000)
	want := bytes.Clone(pcm)
	(&Mixer{On: true}).Process(pcm)
	if !bytes.Equal(pcm, want) {
		t.Fatal("changed what both sides have in common")
	}
}

func TestOneSideReachesTheOther(t *testing.T) {
	apart := func(hz float64) float64 {
		t.Helper()
		pcm := tone(hz, 12000, 0)
		(&Mixer{On: true}).Process(pcm)
		near, other := levels(pcm)
		if near > 12100 {
			t.Errorf("%v Hz got louder: %v", hz, near)
		}
		mirrored := tone(hz, 0, 12000)
		(&Mixer{On: true}).Process(mirrored)
		if r, l := levels(mirrored); math.Abs(l-near) > 1 || math.Abs(r-other) > 1 {
			t.Errorf("%v Hz: %v %v on the left, %v %v on the right", hz, near, other, l, r)
		}
		return 20 * math.Log10(near/other)
	}
	low, middle, high := apart(50), apart(700), apart(6000)
	if math.Abs(low-far) > 0.2 || middle < 6 || high < 15 {
		t.Errorf("apart by %.1f dB at 50 Hz, %.1f at 700, %.1f at 6000", low, middle, high)
	}
}

func TestLoudSoundDoesNotWrap(t *testing.T) {
	var pcm []byte
	for i := range rate / 10 {
		v := int16(math.MaxInt16)
		if i/200&1 != 0 {
			v = math.MinInt16
		}
		pcm = binary.LittleEndian.AppendUint16(pcm, uint16(v))
		pcm = binary.LittleEndian.AppendUint16(pcm, uint16(-max(v, -math.MaxInt16)))
	}
	was := bytes.Clone(pcm)
	(&Mixer{On: true}).Process(pcm)
	for i := 0; i < len(pcm); i += 2 {
		a, b := int16(binary.LittleEndian.Uint16(was[i:])), int16(binary.LittleEndian.Uint16(pcm[i:]))
		if (a < 0) != (b < 0) {
			t.Fatalf("sample %d: %d became %d", i/2, a, b)
		}
	}
}

func TestSwitchingDoesNotClick(t *testing.T) {
	pcm := tone(50, 12000, 0)
	const step = 12000 * 2 * math.Pi * 50 / rate // the tone's own steepest
	m := Mixer{}
	for at := 0; at < len(pcm); at += 4 * 4800 {
		m.Process(pcm[at : at+4*4800])
		m.On = !m.On
	}
	last := [2]float64{}
	for i := 0; i < len(pcm); i += 2 {
		v := float64(int16(binary.LittleEndian.Uint16(pcm[i:])))
		if d := math.Abs(v - last[i/2&1]); d > 2*step {
			t.Fatalf("sample %d jumps by %v", i/2, d)
		}
		last[i/2&1] = v
	}
}

// Blocks may be of any size.
func TestBlocks(t *testing.T) {
	whole := tone(300, 9000, 2000)
	parts := bytes.Clone(whole)
	(&Mixer{On: true}).Process(whole)
	m := Mixer{On: true}
	for rest := parts; len(rest) > 0; {
		n := min(4*701, len(rest))
		m.Process(rest[:n])
		rest = rest[n:]
	}
	if !bytes.Equal(whole, parts) {
		t.Fatal("the sound depends on the blocks")
	}
}
