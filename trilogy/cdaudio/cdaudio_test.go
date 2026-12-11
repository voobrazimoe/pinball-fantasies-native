package cdaudio

import (
	"os"
	"testing"
)

func TestRedBook(t *testing.T) {
	for _, s := range []int{0, 1, 74, 75, 4499, 4500, 28480, 100000} {
		if got := HSG(RedBook(s)); got != s {
			t.Fatalf("HSG(RedBook(%d)) = %d", s, got)
		}
	}
	if RedBook(0) != 0x000200 {
		t.Fatalf("sector 0 is 00:02:00, got %06X", RedBook(0))
	}
}

func TestNoTracks(t *testing.T) {
	d, err := Open(t.TempDir()+"/missing", 1000)
	if err != nil {
		t.Fatal(err)
	}
	if d.Last() != 1 || d.LeadOut() != 1000 {
		t.Fatalf("last %d, lead-out %d", d.Last(), d.LeadOut())
	}
	p := NewPlayer(d, 48000)
	if p.Play(1500, 75); p.Playing() {
		t.Fatal("plays without tracks")
	}
	if b := p.Render(10); len(b) != 40 {
		t.Fatalf("%d bytes", len(b))
	}
}

// CDAUDIO_DIR names a folder with TrackNN.ogg files, such as GOG's MUSIC.
func TestTracks(t *testing.T) {
	dir := os.Getenv("CDAUDIO_DIR")
	if dir == "" {
		t.Skip("CDAUDIO_DIR not set")
	}
	d, err := Open(dir, 28480)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Tracks) == 0 {
		t.Fatal("no tracks")
	}
	tr := d.Tracks[0]
	p := NewPlayer(d, 48000)
	if err := p.Play(tr.Start+75, 150); err != nil {
		t.Fatal(err)
	}
	b := p.Render(48000 * 3)
	if p.Playing() {
		t.Fatal("still plays after 2 s asked")
	}
	loud := 0
	for i := 0; i+1 < 48000*2*4; i += 2 {
		if v := int16(uint16(b[i]) | uint16(b[i+1])<<8); v > 1000 || v < -1000 {
			loud++
		}
	}
	if loud < 1000 {
		t.Fatalf("track %d sounds silent (%d loud samples)", tr.Number, loud)
	}
	for i := 48000 * 2 * 4; i < len(b); i++ {
		if b[i] != 0 {
			t.Fatal("sound after the asked sectors")
		}
	}
}
