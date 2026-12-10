//go:build linux || windows

package desktop

import (
	"testing"
	"time"
)

func TestLatchPlannerWakesJustBeforeNextBlank(t *testing.T) {
	l := latchPlanner{guard: 2 * time.Millisecond}
	base := time.Unix(0, 0)
	period := time.Second / 60
	if got := l.wake(base, 3*time.Millisecond); !got.Equal(base.Add(3 * time.Millisecond)) {
		t.Fatalf("unknown period must keep the fixed offset, got %v", got.Sub(base))
	}
	for i := 0; i < 10; i++ {
		l.vblank(base.Add(time.Duration(i) * period))
	}
	// A missed blank (double interval) must not stretch the period.
	l.vblank(base.Add(11 * period))
	if l.period < period-time.Millisecond/10 || l.period > period+time.Millisecond/10 {
		t.Fatalf("period %v, want about %v", l.period, period)
	}
	l.done(1500 * time.Microsecond)
	v := base.Add(11 * period)
	wake := l.wake(v, 3*time.Millisecond).Sub(v)
	want := period - 1500*time.Microsecond - 2*time.Millisecond
	if diff := wake - want; diff < -200*time.Microsecond || diff > 200*time.Microsecond {
		t.Fatalf("wake %v after blank, want about %v", wake, want)
	}
	// A slow frame raises the lead at once; fast ones lower it only slowly.
	l.done(5 * time.Millisecond)
	l.done(time.Millisecond)
	if l.work < 4800*time.Microsecond {
		t.Fatalf("work estimate dropped too fast: %v", l.work)
	}
	// Work longer than the refresh starts right at the blank.
	l.done(30 * time.Millisecond)
	if got := l.wake(v, 3*time.Millisecond); !got.Equal(v) {
		t.Fatalf("overloaded frame must start at the blank, got %v", got.Sub(v))
	}
	l.off = true
	if got := l.wake(v, 3*time.Millisecond); !got.Equal(v.Add(3 * time.Millisecond)) {
		t.Fatalf("PF12_LATCH=off must keep the fixed offset")
	}
}
