package engine

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"pinballfantasies/internal/frontend"
	"pinballfantasies/internal/testinputs"
)

// HEADPHONES in the options changes the sound at once and nothing else, and
// the sound is the plain one without it.
func TestHeadphonesOption(t *testing.T) {
	play := func(presses int) []byte {
		e, err := Load(testinputs.DemoDir(), t.TempDir(), 0)
		if err != nil {
			t.Fatal(err)
		}
		e.SetCRTSupport(true)
		e.SetTurnSupport(true)
		ns, pcm := int64(0), []byte(nil)
		run := func(n int) {
			for range n {
				ns += 16666667
				if err := e.Advance(ns, func(b []byte) error { pcm = append(pcm, b...); return nil }); err != nil {
					t.Fatal(err)
				}
			}
		}
		run(5)
		e.Key(uint8(frontend.Space))
		run(80)
		e.Key(uint8(frontend.F5))
		run(60)
		for range 7 {
			e.Key(uint8(frontend.Down))
			run(1)
		}
		pcm = nil
		for range 2 {
			if presses > 0 {
				e.Key(uint8(frontend.Enter))
				presses--
			}
			run(60)
		}
		if dir := os.Getenv("PF_SHOTS"); dir != "" {
			f, _ := os.Create(filepath.Join(dir, "options.png"))
			png.Encode(f, e.Frame())
			f.Close()
		}
		return pcm
	}
	plain, on, back := play(0), play(1), play(2)
	if len(plain) != len(on) || len(plain) != len(back) {
		t.Fatal("the lengths differ", len(plain), len(on), len(back))
	}
	half := len(plain) / 2
	if bytes.Equal(plain[:half], on[:half]) || bytes.Equal(plain[half:], on[half:]) {
		t.Fatal("HEADPHONES does not change the sound")
	}
	if tail := half + 48000/50*4; !bytes.Equal(back[tail:], plain[tail:]) {
		t.Fatal("the plain sound is not back")
	}
}
