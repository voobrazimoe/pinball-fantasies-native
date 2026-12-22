//go:build linux || windows

package desktop

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
	"time"
)

func sinePCM(first, frames int) []byte {
	pcm := make([]byte, frames*bytesPerFrame)
	for i := 0; i < frames; i++ {
		v := uint16(int16(12000 * math.Sin(2*math.Pi*440*float64(first+i)/rate)))
		binary.LittleEndian.PutUint16(pcm[i*4:], v)
		binary.LittleEndian.PutUint16(pcm[i*4+2:], v)
	}
	return pcm
}

// play runs a 71 Hz game on a host that wakes at refresh Hz against a device
// that takes period frames at a time, speed times as fast as the game's clock.
// It reports the average queue over the last ten seconds and the gaps after
// the first ten seconds, leaving out the second after the stall.
func play(correct bool, seconds, refresh, speed float64, period int, stallAt, stall float64) (average float64, gaps int) {
	const tick = 676
	var level audioLevel
	var queued, sum float64
	taken, made, pushes := 0.0, 0, 0
	started := false
	pcm := sinePCM(0, tick)
	stalled := false
	for t := 0.0; t < seconds; t += 1 / refresh {
		if !stalled && stall > 0 && t >= stallAt {
			t += stall
			stalled = true
		}
		if started {
			now := math.Floor(t*rate*speed/float64(period)) * float64(period)
			queued -= now - taken
			taken = now
			if queued < 0 {
				if t > 10 && (t < stallAt || t > stallAt+stall+1) {
					gaps++
				}
				queued = 0
			}
		}
		for ; float64(made*tick) <= t*rate; made++ {
			frames := tick
			if started && correct {
				frames = len(level.fit(pcm, int(queued), time.Unix(0, int64((t+1)*1e9)))) / bytesPerFrame
			}
			queued += float64(frames)
			if !started && queued >= audioPreroll {
				started, taken = true, math.Floor(t*rate*speed/float64(period))*float64(period)
			}
		}
		if t > seconds-10 {
			sum += queued
			pushes++
		}
	}
	return sum / float64(pushes) / rate * 1000, gaps
}

func TestAudioLevelHoldsLatency(t *testing.T) {
	for _, c := range []struct {
		name           string
		refresh, speed float64
		stall          float64
	}{
		{"60 Hz", 60, 1, 0}, {"144 Hz", 144, 1, 0},
		{"60 Hz after a stall", 60, 1, .15}, {"144 Hz after a stall", 144, 1, .15},
		{"slow device", 60, .9999, 0}, {"fast device", 60, 1.0001, 0},
	} {
		for _, period := range []int{192, 480, 512} {
			before, beforeGaps := play(false, 1800, c.refresh, c.speed, period, 20, c.stall)
			after, gaps := play(true, 1800, c.refresh, c.speed, period, 20, c.stall)
			t.Logf("%-20s period %d: %5.1f ms, %d gaps; uncorrected %5.1f ms, %d gaps", c.name, period, after, gaps, before, beforeGaps)
			if after > 48 || gaps > 3 {
				t.Errorf("%s: %.1f ms queued, %d gaps", c.name, after, gaps)
			}
		}
	}
}

func TestAudioLevelLeavesGoodQueueAlone(t *testing.T) {
	var l audioLevel
	pcm := sinePCM(0, 676)
	for i := 0; i < 1000; i++ {
		if got := l.fit(pcm, audioMargin+audioSlack/2+i%100, time.Unix(1, int64(i)*14e6)); &got[0] != &pcm[0] || len(got) != len(pcm) {
			t.Fatal("a queue at its margin was changed at batch", i)
		}
	}
}

func TestAudioCorrectionJoins(t *testing.T) {
	pcm := sinePCM(0, 676)
	step := 0
	for i := 1; i < 676; i++ {
		step = max(step, int(math.Abs(float64(pcmSample(pcm, i, 0)-pcmSample(pcm, i-1, 0)))))
	}
	for _, n := range []int{670, 675, 677, 682} {
		got := stretchPCM(pcm, n)
		if len(got) != n*bytesPerFrame || !bytes.Equal(got[:4], pcm[:4]) || !bytes.Equal(got[len(got)-4:], pcm[len(pcm)-4:]) {
			t.Fatal("resampled batch changed its ends or length", n)
		}
		for i := 1; i < n; i++ {
			if d := pcmSample(got, i, 1) - pcmSample(got, i-1, 1); d > step+20 || d < -step-20 {
				t.Fatal("step in the resampled batch", n, i, d)
			}
		}
	}
	got := cutPCM(pcm, 300)
	if len(got) != 376*bytesPerFrame || !bytes.Equal(got[:4], pcm[:4]) || !bytes.Equal(got[len(got)-4:], pcm[len(pcm)-4:]) {
		t.Fatal("cut batch changed its ends or length")
	}
	for i := 1; i < 376; i++ {
		if d := pcmSample(got, i, 0) - pcmSample(got, i-1, 0); d > step+250 || d < -step-250 {
			t.Fatal("step in the cut batch", i, d)
		}
	}
}
