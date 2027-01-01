package settings

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRecordAndPersistence(t *testing.T) {
	dir, seed := t.TempDir(), t.TempDir()
	s := Store{Directory: dir, SeedDirectory: seed}
	c, e := s.Load()
	if e != nil || c != Defaults() {
		t.Fatal(c, e)
	}
	source := []byte{1, 1, 2, 1, 1, 0}
	os.WriteFile(filepath.Join(seed, "PINBALL.CFG"), source, 0600)
	c, e = s.Load()
	if e != nil || c != (Config{Balls: 1, Angle: 1, ScrollMode: ScrollSoft, Music: 1, Resolution: 1}) {
		t.Fatal(c, e)
	}
	c.Cycle(2)
	if e = s.Save(c); e != nil {
		t.Fatal(e)
	}
	got, e := s.Load()
	if e != nil || got != c {
		t.Fatal(got, e)
	}
	b, _ := os.ReadFile(filepath.Join(seed, "PINBALL.CFG"))
	if !bytes.Equal(b, source) {
		t.Fatal("modified seed")
	}
	for _, bad := range [][]byte{nil, {0, 0, 1}, {2, 0, 1, 0, 0, 0}, {0, 0, 3, 0, 0, 0}, {0, 0, 1, 0, 0, 2}, make([]byte, 7)} {
		os.WriteFile(filepath.Join(dir, "PINBALL.CFG"), bad, 0600)
		got, e = s.Load()
		if e != nil || got != Defaults() {
			t.Fatal("fallback", got, e)
		}
	}
	for row := 0; row < 5; row++ {
		c = Defaults()
		initial := c
		n := 2
		if row == 2 {
			n = 4
		}
		for i := 0; i < n; i++ {
			c.Cycle(row)
		}
		if c != initial {
			t.Fatal("cycle", row, c)
		}
	}
}
func TestMonoDACIntegerMean(t *testing.T) {
	var p [768]byte
	p[0], p[1], p[2] = 252, 128, 4
	p = MonoDAC(p)
	if p[0] != 130 || p[1] != 130 || p[2] != 130 {
		t.Fatal(p[:3])
	}
}

func TestNativeVersionMigrationValidation(t *testing.T) {
	for mode := byte(0); mode < 2; mode++ {
		raw := []byte{1, 1, 2, 1, 1, mode}
		legacy, e := DecodeLegacy(raw)
		if e != nil || legacy.Mode != mode {
			t.Fatal(legacy, e)
		}
		c, e := Decode(raw)
		if e != nil || c != (Config{Balls: 1, Angle: 1, ScrollMode: ScrollSoft, Music: 1, Resolution: 1}) {
			t.Fatal(c, e)
		}
		if string(c.Bytes()[:4]) != "PFNC" {
			t.Fatal("legacy written")
		}
	}
	for scroll := ScrollHard; scroll <= ScrollOff; scroll++ {
		c := Legacy()
		c.ScrollMode = scroll
		got, e := Decode(c.Bytes())
		if e != nil || got != c {
			t.Fatal(got, e)
		}
		for n := 0; n < len(c.Bytes()); n++ {
			if _, e := Decode(c.Bytes()[:n]); e == nil {
				t.Fatal("truncation accepted", n)
			}
		}
	}
	for _, raw := range [][]byte{{'P', 'F', 'N', 'C', 2, 5, 0, 0, 0, 0, 0}, {'P', 'F', 'N', 'C', 1, 5, 0, 0, 4, 0, 0}, {'P', 'F', 'N', 'C', 1, 4, 0, 0, 0, 0, 0}, {'P', 'F', 'N', 'C', 1, 5, 0, 0, 0, 0, 0, 0}} {
		if _, e := Decode(raw); e == nil {
			t.Fatal("bad native accepted", raw)
		}
	}
}

func TestNativeStoreFallbackAndInvalidSave(t *testing.T) {
	s := Store{Directory: t.TempDir(), SeedDirectory: t.TempDir()}
	future := []byte{'P', 'F', 'N', 'C', 9, 5, 0, 0, 0, 0, 0}
	path := filepath.Join(s.Directory, "PINBALL.CFG")
	if e := os.WriteFile(path, future, 0600); e != nil {
		t.Fatal(e)
	}
	c, e := s.Load()
	if e != nil || c != Defaults() {
		t.Fatal("future fallback", c, e)
	}
	unchanged, _ := os.ReadFile(path)
	if !bytes.Equal(unchanged, future) {
		t.Fatal("load rewrote future format")
	}
	if e = s.Save(Config{ScrollMode: 4}); e == nil {
		t.Fatal("invalid save accepted")
	}
	unchanged, _ = os.ReadFile(path)
	if !bytes.Equal(unchanged, future) {
		t.Fatal("invalid save replaced config")
	}
	native := Config{Balls: 1, Angle: 1, ScrollMode: ScrollOff, Music: 1, Resolution: 1}
	if e = s.Save(native); e != nil {
		t.Fatal(e)
	}
	raw, _ := os.ReadFile(path)
	if !bytes.Equal(raw, []byte{'P', 'F', 'N', 'C', 1, 5, 1, 1, 3, 1, 1}) {
		t.Fatal("native wire encoding", raw)
	}
	got, e := s.Load()
	if e != nil || got != native {
		t.Fatal(got, e)
	}
	entries, _ := os.ReadDir(s.Directory)
	if len(entries) != 1 {
		t.Fatal("atomic temporary file leak")
	}
}

func TestCRTWireVersion(t *testing.T) {
	cfg := Legacy()
	old := []byte{'P', 'F', 'N', 'C', 2, 6, 0, 1, 2, 0, 1, 1}
	if got, err := Decode(old); err != nil || got.CRT != CRTLottesFast {
		t.Fatalf("v2 CRT ON did not migrate to Lottes Fast: %v, %v", got, err)
	}
	old[11] = 2
	if _, err := Decode(old); err == nil {
		t.Fatal("v2 accepted a CRT profile")
	}
	cfg.CRT = CRTHyllian
	wire := cfg.Bytes()
	if !bytes.Equal(wire, []byte{'P', 'F', 'N', 'C', 3, 6, 0, 1, 2, 0, 1, 2}) {
		t.Fatalf("unexpected CRT config %v", wire)
	}
	if got, err := Decode(wire); got != cfg || err != nil {
		t.Fatalf("decode CRT config: %v, %v", got, err)
	}
	wire[len(wire)-1] = 4
	if _, err := Decode(wire); err == nil {
		t.Fatal("accepted an invalid CRT value")
	}
}

func TestFullscreenPreference(t *testing.T) {
	directory := t.TempDir()
	game := Store{Directory: directory}
	if err := game.Save(Legacy()); err != nil {
		t.Fatal(err)
	}
	if got, err := LoadFullscreen(directory); got || err != nil {
		t.Fatalf("first launch fullscreen = %t, %v", got, err)
	}
	for _, value := range []bool{true, false} {
		if err := SaveFullscreen(directory, value); err != nil {
			t.Fatal(err)
		}
		if got, err := LoadFullscreen(directory); got != value || err != nil {
			t.Fatalf("relaunch fullscreen = %t, %v, want %t", got, err, value)
		}
	}
	if got, err := game.Load(); got != Legacy() || err != nil {
		t.Fatalf("fullscreen changed game settings: %v, %v", got, err)
	}
}

// Each view keeps its own place of the matrix; the row changes the chosen
// view's.
func TestMatrixPlaceOfTheWholeTable(t *testing.T) {
	c := Defaults()
	c.ScrollMode = ScrollOff
	if c.MatrixY() != 0 || c.TableY() != 33 || c.Values()[6] != "TOP   " {
		t.Fatal("the whole table has the matrix on top by default", c)
	}
	c.Cycle(6)
	if c.MatrixY() != 576 || c.TableY() != 0 || c.Values()[6] != "BOTTOM" || c.MatrixTop != 0 {
		t.Fatal("matrix below the whole table", c)
	}
	for _, crt := range []CRTMode{CRTOff, CRTPiLite} {
		for top := byte(0); top < 2; top++ {
			c.CRT, c.MatrixTop = crt, top
			if got, e := Decode(c.Bytes()); e != nil || got != c {
				t.Fatal(got, e)
			}
			if got := Defaults().ApplyText(c.Text()); got != c {
				t.Fatal("settings.ini", got)
			}
		}
	}
	c.ScrollMode, c.MatrixTop = ScrollSoft, 0
	if c.MatrixY() != 207 || c.Values()[6] != "BOTTOM" {
		t.Fatal("scrolling view", c)
	}
}

func TestMatrixPlace(t *testing.T) {
	c := Defaults()
	if c.MatrixY() != 207 || c.TableY() != 0 || c.Bytes()[4] != 1 {
		t.Fatal("DOS keeps the matrix below the field", c.MatrixY(), c.TableY())
	}
	c.Cycle(6)
	if c.MatrixY() != 0 || c.TableY() != 33 || c.RenderHeight() != 207 || c.FullTable() {
		t.Fatal("matrix on top", c)
	}
	for _, crt := range []CRTMode{CRTOff, CRTPiLite} {
		c.CRT = crt
		got, e := Decode(c.Bytes())
		if e != nil || got != c {
			t.Fatal(got, e)
		}
		if got := Defaults().ApplyText(c.Text()); got != c {
			t.Fatal("settings.ini", got)
		}
	}
}

func TestPadHintsAreKept(t *testing.T) {
	c := Defaults()
	if c.PadHints != 0 {
		t.Fatal("the hints are on by default")
	}
	c.Cycle(8)
	for _, c := range []Config{c, {CRT: CRTPiLite, MatrixTop: 1, WholeBottom: 1, Turn: 2, PadHints: 1}} {
		if got, e := Decode(c.Bytes()); e != nil || got != c || c.PadHints != 1 {
			t.Fatal(got, e)
		}
		if got := Defaults().ApplyText(c.Text()); got != c {
			t.Fatal("settings.ini", got)
		}
	}
	c.Cycle(8)
	if c != Defaults() {
		t.Fatal("PAD HINTS does not switch back", c)
	}
}

func TestHeadphonesAreKept(t *testing.T) {
	c := Defaults()
	if c.Headphones != 0 {
		t.Fatal("on by default")
	}
	c.Cycle(9)
	for _, c := range []Config{c, {CRT: CRTPiLite, MatrixTop: 1, WholeBottom: 1, Turn: 2, PadHints: 1, Headphones: 1}} {
		if got, e := Decode(c.Bytes()); e != nil || got != c || c.Headphones != 1 {
			t.Fatal(got, e)
		}
		if got := Defaults().ApplyText(c.Text()); got != c {
			t.Fatal("settings.ini", got)
		}
	}
	c.Cycle(9)
	if c != Defaults() {
		t.Fatal("HEADPHONES does not switch back", c)
	}
}

func TestTurnIsKept(t *testing.T) {
	c := Defaults()
	for c.Turn = 1; c.Turn < 3; c.Turn++ {
		for _, c := range []Config{c, {CRT: CRTPiLite, WholeBottom: 1, Turn: c.Turn}} {
			if got, e := Decode(c.Bytes()); e != nil || got != c {
				t.Fatal(got, e)
			}
			if got := Defaults().ApplyText(c.Text()); got != c {
				t.Fatal("settings.ini", got)
			}
		}
	}
	if c.Validate() == nil {
		t.Fatal("a fourth turn is taken")
	}
}
