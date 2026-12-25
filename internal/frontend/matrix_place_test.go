package frontend

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"pinballfantasies/internal/settings"
	"pinballfantasies/internal/testinputs"
)

// The matrix on top is the DOS frame with its two parts swapped, on every
// screen of a table. PF_DELUXE_CD_DATA adds the four tables of a full game.
func TestMatrixOnTopSwapsTheFrame(t *testing.T) {
	type game struct {
		dir    string
		tables int
	}
	games := []game{{testinputs.DemoDir(), 1}}
	if dir := os.Getenv("PF_DELUXE_CD_DATA"); dir != "" {
		games = append(games, game{dir, 4})
	}
	for _, g := range games {
		for table := 1; table <= g.tables; table++ {
			for resolution := byte(0); resolution < 3; resolution++ { // 2 is the whole table
				load := func(top byte) *Runtime {
					r, err := LoadConfigured(g.dir, nil, &settings.Store{Directory: t.TempDir()})
					if err != nil {
						t.Fatal(err)
					}
					c := settings.Defaults()
					c.Resolution, c.MatrixTop = resolution, top
					if resolution == 2 {
						c.Resolution, c.MatrixTop = 0, 0
						c.ScrollMode, c.WholeBottom = settings.ScrollOff, 1-top
					}
					r.Model.Settings = c
					runKey(t, r, Space)
					runKey(t, r, Key(int(F1)+table-1))
					return r
				}
				below, above := load(0), load(1)
				compare := func(screen string) {
					t.Helper()
					want, got := below.Frame(), above.Frame()
					field := want.Rect.Dy() - 33
					swapped := image.NewRGBA(want.Rect)
					draw.Draw(swapped, image.Rect(0, 0, 320, 33), want, image.Pt(0, field), draw.Src)
					draw.Draw(swapped, image.Rect(0, 33, 320, field+33), want, image.Point{}, draw.Src)
					if got.Rect != want.Rect || !bytes.Equal(got.Pix, swapped.Pix) {
						t.Fatalf("table %d resolution %d %s: not the DOS frame with the matrix moved", table, resolution, screen)
					}
					if dir := os.Getenv("PF_MATRIX_SHOTS"); dir != "" {
						f, err := os.Create(filepath.Join(dir, fmt.Sprintf("%d-%d-%d-%s.png", g.tables, table, resolution, screen)))
						if err != nil {
							t.Fatal(err)
						}
						png.Encode(f, got)
						f.Close()
					}
				}
				both := func(ticks int, keys ...Key) {
					for _, r := range []*Runtime{below, above} {
						for _, k := range keys {
							runKey(t, r, k)
						}
						runTicks(t, r, ticks)
					}
				}
				compare("attract")
				both(120)
				compare("attract-later")
				both(150, Enter)
				if below.Model.Mode != Playing {
					t.Fatal("play did not start", below.Model.Mode)
				}
				compare("play")
				both(3, P)
				if below.Model.Mode != Paused {
					t.Fatal("not paused", below.Model.Mode)
				}
				compare("paused")
			}
		}
	}
}
