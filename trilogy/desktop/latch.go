//go:build linux || windows

package desktop

import (
	"os"
	"strconv"
	"time"
)

// latchPlanner decides when, after a vertical blank, the host should read
// input, run the due ticks and draw. Waking right after the blank and drawing
// leaves the finished frame waiting for most of a refresh before the display
// takes it; waking just early enough to finish before the next blank shows the
// same frame at the same moment with input read almost a refresh later.
//
// The lead before the next blank is the measured work (peak-held, slowly
// decaying) plus a guard for the compositor and timer precision. Until the
// refresh period is known, or when PF12_LATCH=off, the host keeps its fixed
// offset after the blank.
type latchPlanner struct {
	off    bool
	guard  time.Duration
	period time.Duration
	work   time.Duration
	last   time.Time
	woke   time.Time
	count  int
}

func newLatchPlanner() latchPlanner {
	l := latchPlanner{guard: 2 * time.Millisecond, off: os.Getenv("PF12_LATCH") == "off"}
	if ms, e := strconv.ParseFloat(os.Getenv("PF12_LATCH_GUARD_MS"), 64); e == nil && ms >= 0 && ms <= 10 {
		l.guard = time.Duration(ms * float64(time.Millisecond))
	}
	return l
}

// vblank records the time a vertical-blank wait returned.
func (l *latchPlanner) vblank(t time.Time) {
	if !l.last.IsZero() {
		d := t.Sub(l.last)
		switch {
		case d < 2*time.Millisecond || d > 60*time.Millisecond:
			// Not a refresh interval: a stall, a mode change or a spurious wake.
		case l.period == 0 || d < l.period*3/4:
			// A shorter interval is the real period; a missed blank only doubles it.
			l.period = d
		case d <= l.period*5/4:
			l.period += (d - l.period) / 16
		}
	}
	l.last = t
}

// wake returns when to start the frame after the blank at v. fallback is the
// fixed offset used while the plan is unknown or disabled.
func (l *latchPlanner) wake(v time.Time, fallback time.Duration) time.Time {
	if l.off || l.period == 0 {
		return v.Add(fallback)
	}
	start := l.period - l.lead()
	if start < 0 {
		start = 0
	}
	return v.Add(start)
}

func (l *latchPlanner) lead() time.Duration { return l.work + l.guard }

// done records how long the frame took from waking to handing it over.
func (l *latchPlanner) done(work time.Duration) {
	if work < 0 || work > time.Second {
		return
	}
	if work >= l.work {
		l.work = work
	} else {
		l.work -= (l.work - work) / 32
	}
	l.count++
}

func ms(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }

// sleepUntil sleeps until t; the guard absorbs the timer's precision.
func sleepUntil(t time.Time) {
	if d := time.Until(t); d > 0 {
		time.Sleep(d)
	}
}
