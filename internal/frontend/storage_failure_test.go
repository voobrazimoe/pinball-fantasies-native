package frontend

import (
	"os"
	"path/filepath"
	"testing"

	"pinballfantasies/internal/settings"
)

// A state folder that cannot be written must not end the game.
func TestSettingsWriteFailureStillQuits(t *testing.T) {
	m, err := New(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, nil, 0600); err != nil {
		t.Fatal(err)
	}
	m.SettingsStore = &settings.Store{Directory: blocked}
	m.Mode = Selector
	if err := m.Update(Input{Keys: []Key{Escape}}); err != nil || m.Mode != Quit {
		t.Fatalf("selector quit: %v %v", err, m.Mode)
	}
	if err := m.Update(Input{Close: true}); err != nil || m.Mode != Quit {
		t.Fatalf("close: %v %v", err, m.Mode)
	}
}

// A damaged high-score file must not keep the game from starting.
func TestDamagedHighScoresFallBack(t *testing.T) {
	seed, dir := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(seed, "TABLE2.HI"), []byte("junk"), 0600); err != nil {
		t.Fatal(err)
	}
	damaged := make([]byte, 60)
	if err := os.WriteFile(filepath.Join(dir, "TABLE1.HI"), damaged, 0600); err != nil {
		t.Fatal(err)
	}
	m, err := New(FileStore{Directory: dir, SeedDirectory: seed}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if m.Scores[0] != Defaults(1) || m.Scores[1] != Defaults(2) {
		t.Fatal("defaults not used")
	}
	if b, err := os.ReadFile(filepath.Join(dir, "TABLE1.HI.damaged")); err != nil || len(b) != len(damaged) {
		t.Fatalf("damaged file not kept: %v", err)
	}
}
