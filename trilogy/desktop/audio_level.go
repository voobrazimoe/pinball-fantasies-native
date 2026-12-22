//go:build linux || windows

package desktop

import (
	"encoding/binary"
	"time"
)

const (
	audioPreroll    = 2048       // frames queued before the device starts, 43 ms
	audioMargin     = rate / 100 // least audio left when the next batch arrives
	audioMarginMax  = rate * 3 / 100
	audioMarginStep = rate / 200
	audioSlack      = rate / 200 // no correction this close to the margin
	audioBacklog    = 4096       // above this, 85 ms, the excess is cut at once
	audioWindow     = 128        // batches between two decisions, about two seconds
	audioFade       = 128        // crossfade of a cut
)

// audioLevel keeps the output queue short. The game makes sound on its own
// clock and the device plays it on another, and after a stall the game sends
// everything it owes, so a plain queue only gets longer: every sound then comes
// that much later until the queue overflows.
//
// It watches the least audio left when a batch arrives, which is what protects
// against a gap, and steers it to a margin by making batches a few frames
// shorter or longer, too little to hear. Batches pass unchanged while the
// margin is right. A long backlog is cut with a crossfade.
type audioLevel struct {
	margin int // grows after short gaps; 0 is audioMargin
	least  int // over the current window
	count  int
	owed   int // frames still to remove, or to add when negative
	last   time.Time
}

// restart forgets the measurements, not the margin: the queue was cleared.
func (l *audioLevel) restart() { *l = audioLevel{margin: l.margin} }

// fit returns pcm, or a corrected copy, for a playing queue that still holds
// queued frames at now.
func (l *audioLevel) fit(pcm []byte, queued int, now time.Time) []byte {
	if l.margin == 0 {
		l.margin = audioMargin
	}
	gap := now.Sub(l.last)
	first := l.last.IsZero()
	l.last = now
	if queued <= 0 {
		// The host's ordinary jitter used up the margin: keep a larger one. A
		// long stall says nothing about the margin.
		if !first && gap < 40*time.Millisecond {
			l.margin = min(l.margin+audioMarginStep, audioMarginMax)
		}
		l.count, l.owed = 0, 0
		return pcm
	}
	frames := len(pcm) / bytesPerFrame
	if excess := queued - audioBacklog; excess > 0 {
		l.count, l.owed = 0, 0
		return cutPCM(pcm, min(excess, frames-audioFade))
	}
	if l.count == 0 || queued < l.least {
		l.least = queued
	}
	if l.count++; l.count == audioWindow {
		l.count, l.owed = 0, 0
		if d := l.least - l.margin; d > audioSlack || d < -audioSlack {
			l.owed = d
		}
	}
	if l.owed == 0 {
		return pcm
	}
	// 0.3% of a batch, 0.6% while far off.
	step := max(frames/340, 1)
	if l.owed > rate/50 {
		step *= 2
	}
	if l.owed > 0 {
		step = min(step, l.owed)
	} else {
		step = -min(step, -l.owed)
	}
	l.owed -= step
	// The window measures a settled queue.
	l.count = 0
	return stretchPCM(pcm, frames-step)
}

func pcmSample(pcm []byte, frame, channel int) int {
	return int(int16(binary.LittleEndian.Uint16(pcm[frame*bytesPerFrame+2*channel:])))
}

func putPCM(pcm []byte, frame, channel, v int) {
	binary.LittleEndian.PutUint16(pcm[frame*bytesPerFrame+2*channel:], uint16(int16(max(-32768, min(32767, v)))))
}

// cutPCM drops n frames, fading from the start of the batch into what follows
// the cut, so both ends still meet their neighbours.
func cutPCM(pcm []byte, n int) []byte {
	if n <= 0 {
		return pcm
	}
	out := append([]byte(nil), pcm[n*bytesPerFrame:]...)
	for i := 0; i < audioFade; i++ {
		for ch := 0; ch < 2; ch++ {
			a, b := pcmSample(pcm, i, ch), pcmSample(pcm, n+i, ch)
			putPCM(out, i, ch, (a*(audioFade-i)+b*i)/audioFade)
		}
	}
	return out
}

// stretchPCM resamples a whole batch to n frames with cubic interpolation. The
// first and last frames stay, so batches join without a step.
func stretchPCM(pcm []byte, n int) []byte {
	frames := len(pcm) / bytesPerFrame
	if n == frames || n < 2 || frames < 2 {
		return pcm
	}
	out := make([]byte, n*bytesPerFrame)
	at := func(i, ch int) float64 { return float64(pcmSample(pcm, max(0, min(frames-1, i)), ch)) }
	for i := 0; i < n; i++ {
		pos := i * (frames - 1)
		k, t := pos/(n-1), float64(pos%(n-1))/float64(n-1)
		for ch := 0; ch < 2; ch++ {
			a, b, c, d := at(k-1, ch), at(k, ch), at(k+1, ch), at(k+2, ch)
			v := b + t/2*(c-a+t*(2*a-5*b+4*c-d+t*(3*(b-c)+d-a)))
			if v < 0 {
				v -= .5
			} else {
				v += .5
			}
			putPCM(out, i, ch, int(v))
		}
	}
	return out
}
