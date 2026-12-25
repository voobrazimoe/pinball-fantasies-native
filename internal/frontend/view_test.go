package frontend

import (
	"os"
	"testing"

	"pinballfantasies/internal/settings"
	"pinballfantasies/internal/testinputs"
)

func TestViewKeySwitchesWholeTable(t *testing.T) {
	dir := testinputs.DemoDir()
	tables, first := 1, Playing // the demo goes straight to play
	if d := os.Getenv("PF_DELUXE_CD_DATA"); d != "" {
		dir, tables, first = d, 4, TableAttract
	}
	for table := 1; table <= tables; table++ {
		store := &settings.Store{Directory: t.TempDir()}
		load := func() *Runtime {
			r, err := LoadConfigured(dir, nil, store)
			if err != nil {
				t.Fatal(err)
			}
			return r
		}
		r := load()
		r.Model.Settings.ScrollMode = settings.ScrollHard
		runKey(t, r, V) // no table yet
		if r.Model.ViewPicks != 0 {
			t.Fatal("V worked before a table")
		}
		runKey(t, r, Space)
		runKey(t, r, Key(int(F1)+table-1))
		check := func(where string, mode Mode, scroll settings.ScrollMode, height int) {
			t.Helper()
			saved, err := store.Load()
			if err != nil {
				t.Fatal(err)
			}
			live := r.Model.Session.(playfieldOwner).PlayfieldPhysics().Settings.ScrollMode
			if h := r.Frame().Rect.Dy(); r.Model.Mode != mode || live != scroll || saved.ScrollMode != scroll || h != height {
				t.Fatalf("table %d %s: mode %v live %v saved %v height %d", table, where, r.Model.Mode, live, saved.ScrollMode, h)
			}
		}
		runKey(t, r, V)
		check("first whole", first, settings.ScrollOff, 609)
		runKey(t, r, V)
		check("first scrolling", first, settings.ScrollHard, 240)
		if first == TableAttract {
			runKey(t, r, Enter)
		}
		runTicks(t, r, 150)
		runKey(t, r, V)
		check("play whole", Playing, settings.ScrollOff, 609)
		runTicks(t, r, 40)
		runKey(t, r, P)
		runKey(t, r, V)
		check("paused scrolling", Paused, settings.ScrollHard, 240)
		runKey(t, r, V)
		check("paused whole", Paused, settings.ScrollOff, 609)
		// A new launch in the whole view scrolls as DOS does by default.
		r = load()
		runKey(t, r, Space)
		runKey(t, r, Key(int(F1)+table-1))
		runKey(t, r, V)
		check("next launch", first, settings.ScrollMedium, 240)
	}
}

func TestViewKeyStaysALetter(t *testing.T) {
	m, err := New(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []Mode{Initials, QuitQuestion, Options, Selector} {
		m.Mode = mode
		if m.viewKey(V) {
			t.Fatalf("V taken in mode %v", mode)
		}
	}
}
