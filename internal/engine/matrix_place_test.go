package engine

import (
	"testing"

	"pinballfantasies/internal/frontend"
	"pinballfantasies/internal/settings"
	"pinballfantasies/internal/testinputs"
)

// A tall screen shows the whole table whatever SCROLLING says, so MATRIX
// changes the place in that view there and leaves the scrolling view's alone.
func TestMatrixOptionOnATallScreen(t *testing.T) {
	for _, tall := range []bool{false, true} {
		rt, err := frontend.LoadConfigured(testinputs.DemoDir(), nil, &settings.Store{Directory: t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		e := New(rt, 0)
		e.SetPresentation(tall)
		m := rt.Model
		ns := int64(0)
		wait := func(done func() bool) {
			t.Helper()
			for i := 0; i < 2000 && !done(); i++ {
				ns += 14_000_000
				if err := e.Advance(ns, nil); err != nil {
					t.Fatal(err)
				}
			}
			if !done() {
				t.Fatal("no change", m.Mode)
			}
		}
		press := func(k frontend.Key) {
			e.Key(uint8(k))
			tick := m.Tick
			wait(func() bool { return m.Tick > tick+1 })
		}
		press(frontend.Space)
		press(frontend.F5)
		wait(func() bool { return m.Mode == frontend.Options && m.OptionTick > 50 })
		press(frontend.Enter) // BALLS answers Enter on both
		if m.Settings.Balls != 1 {
			t.Fatal("balls", m.Settings)
		}
		for i := 0; i < 5; i++ {
			press(frontend.Down)
		}
		press(frontend.Enter)
		want := settings.Defaults()
		want.Balls = 1
		if tall {
			want.WholeBottom = 1
		} else {
			want.MatrixTop = 1
		}
		if m.Settings != want {
			t.Fatalf("tall %v: %+v", tall, m.Settings)
		}
		press(frontend.Escape)
		wait(func() bool { return m.Mode == frontend.Selector })
	}
}
