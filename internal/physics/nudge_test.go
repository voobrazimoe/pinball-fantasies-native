package physics

import (
	"os"
	"path/filepath"
	"testing"

	"pinballfantasies/internal/datalayout"
	"pinballfantasies/internal/testinputs"
)

func demoTable(t *testing.T) *Table {
	t.Helper()
	path := filepath.Join(testinputs.DemoDir(), "TABLE1.PRG")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	prg, err := datalayout.PreparePRGForProfile(datalayout.PartyLandDemoProfile, "TABLE1.PRG", data)
	if err != nil {
		t.Fatal(err)
	}
	tb, err := DecodePartyLand(prg)
	if err != nil {
		t.Fatal(err)
	}
	return tb
}

// A ball held on a raised flipper jumps when the table is nudged: sc_newdir
// adds SCREENHAST to the ball's speed before the bounce and subtracts it after.
func TestNudgeThrowsHeldBall(t *testing.T) {
	tb := demoTable(t)
	for _, nudge := range []bool{false, true} {
		g := New(tb)
		in := Inputs{Left: true}
		sync := func(n int) {
			for i := 0; i < n; i++ {
				if err := g.Sync(in); err != nil {
					t.Fatal(err)
				}
			}
		}
		sync(40)
		f := g.Flippers[0]
		g.SetBall(f.CenterX+20, f.CenterY-60, 0, 0, false)
		sync(400)
		rest, top := g.Ball.PixelY, g.Ball.PixelY
		for i := 0; i < 60; i++ {
			in.Tilt = nudge && i < 4
			sync(1)
			top = min(top, g.Ball.PixelY)
		}
		if rise := rest - top; nudge && rise < 20 || !nudge && rise > 1 {
			t.Fatalf("nudge %v: ball rose %d pixels", nudge, rise)
		}
	}
}

func TestNudgeLeavesSlopes(t *testing.T) {
	g := New(demoTable(t))
	for y := int16(10); y < 550; y++ {
		for x := int16(5); x < 305; x++ {
			g.Ball = Ball{PixelX: x, PixelY: y, High: true}
			g.ScreenOffset = 0
			g.checkRamps()
			gx, gy := g.Ball.GX, g.Ball.GY
			g.Ball.GX, g.Ball.GY = 0, 0
			g.ScreenOffset = 4
			g.checkRamps()
			if g.Ball.GX != gx || g.Ball.GY != gy {
				t.Fatalf("at %d,%d the slope is %d,%d and %d,%d in a nudge", x, y, gx, gy, g.Ball.GX, g.Ball.GY)
			}
		}
	}
}
