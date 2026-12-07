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

func TestStoreTextWinsAndIsKept(t *testing.T) {
	dir := t.TempDir()
	plain := Store{Directory: dir}
	if err := plain.Save(Defaults()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, TextName)); !os.IsNotExist(err) {
		t.Fatalf("settings.ini written without a launcher: %v", err)
	}
	launcher := Store{Directory: dir, Text: true}
	c := Defaults()
	c.Music = 1
	if err := launcher.Save(c); err != nil {
		t.Fatal(err)
	}
	// The launcher edits the text file between runs; it wins over PINBALL.CFG.
	if err := os.WriteFile(filepath.Join(dir, TextName), []byte("angle=low\nmusic=off\ncrt=lottes\n"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := plain.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.Angle != 1 || got.Music != 1 || got.CRT != CRTLottesFast {
		t.Fatalf("text not applied: %+v", got)
	}
	// An existing settings.ini keeps following in-game saves.
	got.Balls = 1
	if err := plain.Save(got); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, TextName))
	if again := Defaults().ApplyText(b); again != got {
		t.Fatalf("text after save %+v, want %+v", again, got)
	}
}
