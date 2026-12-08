package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTextRoundTrip(t *testing.T) {
	for _, c := range []Config{Defaults(), {Balls: 1, Angle: 1, ScrollMode: ScrollOff, Music: 1, Resolution: 1, CRT: CRTPiLite}} {
		if got := Defaults().ApplyText(c.Text()); got != c {
			t.Fatalf("round trip %+v -> %+v", c, got)
		}
	}
}

func TestTextIgnoresJunk(t *testing.T) {
	text := "[Pinball]\n; comment\nangle = LOW\nballs=7\ncrt=\"hyllian\"\nunknown=1\nnoequals\n"
	got := Defaults().ApplyText([]byte(text))
	want := Defaults()
	want.Angle, want.CRT = 1, CRTHyllian
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestStoreTextOnlyUnderLauncher(t *testing.T) {
	dir := t.TempDir()
	plain := Store{Directory: dir}
	if err := plain.Save(Defaults()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, TextName)); !os.IsNotExist(err) {
		t.Fatalf("settings.ini written without a launcher: %v", err)
	}
	// The launcher edits the text file between runs.
	if err := os.WriteFile(filepath.Join(dir, TextName), []byte("angle=low\nmusic=off\ncrt=lottes\n"), 0600); err != nil {
		t.Fatal(err)
	}
	// Without the launcher it is ignored: the game works as before.
	if got, err := plain.Load(); err != nil || got != Defaults() {
		t.Fatalf("plain load %+v, %v", got, err)
	}
	launcher := Store{Directory: dir, Text: true}
	got, err := launcher.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.Angle != 1 || got.Music != 1 || got.CRT != CRTLottesFast {
		t.Fatalf("text not applied: %+v", got)
	}
	// ...and is written straight back into the game's own PINBALL.CFG.
	raw, err := os.ReadFile(filepath.Join(dir, "PINBALL.CFG"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg, err := Decode(raw); err != nil || cfg != got {
		t.Fatalf("PINBALL.CFG after load %+v, %v; want %+v", cfg, err, got)
	}
	// F5 saves keep settings.ini in step.
	got.Balls = 1
	if err := launcher.Save(got); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, TextName))
	if again := Defaults().ApplyText(b); again != got {
		t.Fatalf("text after save %+v, want %+v", again, got)
	}
}

func TestLauncherFullscreen(t *testing.T) {
	dir := t.TempDir()
	if fs, err := LoadLauncherFullscreen(dir); err != nil || fs {
		t.Fatalf("empty dir: %v %v", fs, err)
	}
	if err := os.WriteFile(filepath.Join(dir, TextName), []byte("balls=5\nfullscreen=on\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if fs, err := LoadLauncherFullscreen(dir); err != nil || !fs {
		t.Fatalf("settings.ini on: %v %v", fs, err)
	}
	if fs, _ := LoadFullscreen(dir); !fs {
		t.Fatal("fullscreen.cfg not updated")
	}
	if err := SaveLauncherFullscreen(dir, false); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, TextName))
	if string(b) != "balls=5\nfullscreen=off\n" {
		t.Fatalf("settings.ini = %q", b)
	}
	store := Store{Directory: dir, Text: true}
	c := Defaults()
	if err := store.Save(c); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(filepath.Join(dir, TextName))
	if fs, ok := textFullscreen(b); !ok || fs {
		t.Fatalf("F5 save lost the fullscreen key: %q", b)
	}
}
