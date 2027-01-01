package frontend

import (
	"os"
	"strings"
	"testing"

	"pinballfantasies/internal/gameplay"
	"pinballfantasies/internal/settings"
)

// The port's keys leave every letter of the original cheats alone in attract,
// where they are typed.
func TestCheatsReachTheGame(t *testing.T) {
	m, err := New(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	m.CRTAvailable, m.TurnAvailable, m.Mode = true, true, TableAttract
	const letters = "QWERTYUIOP....ASDFGHJKL.....ZXCVBNM......*" // from make code 16
	for _, cheat := range gameplay.OriginalCheats {
		for _, letter := range cheat.Word {
			if m.ownKey(Key(16 + strings.IndexRune(letters, letter))) {
				t.Errorf("%s: the port takes %c", cheat.Word, letter)
			}
		}
	}

	dir := os.Getenv("PF_DELUXE_CD_DATA")
	if dir == "" {
		return
	}
	for table := range 4 {
		r, err := LoadConfigured(dir, nil, &settings.Store{Directory: t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		r.Model.CRTAvailable, r.Model.TurnAvailable = true, true
		runKey(t, r, Space)
		runKey(t, r, F1+Key(table))
		for _, cheat := range gameplay.OriginalCheats {
			r.Model.cheatTimeline = nil
			for _, letter := range cheat.Word {
				runKey(t, r, Key(16+strings.IndexRune(letters, letter)))
				runTicks(t, r, 5)
			}
			if r.Model.cheatTimeline == nil {
				t.Errorf("table %d: %s does nothing", table+1, cheat.Word)
			}
		}
	}
}

func TestHeadphonesKey(t *testing.T) {
	store := &settings.Store{Directory: t.TempDir()}
	m, err := New(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	m.SettingsStore = store
	for mode := Startup; mode <= Quit; mode++ {
		m.Mode = mode
		if taken := m.ownKey(H); taken != (mode == Playing || mode == Paused) {
			t.Fatalf("H taken %v in mode %v", taken, mode)
		}
	}
	m.Mode = Playing
	m.ownKey(H) // the third time
	if saved, err := store.Load(); err != nil || m.Settings.Headphones != 1 || saved.Headphones != 1 || m.HeadphonesPicks != 3 {
		t.Fatal("not switched and saved", m.Settings, saved, err)
	}
}
