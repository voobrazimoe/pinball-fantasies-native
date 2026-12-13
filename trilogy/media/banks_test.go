package media

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestSamples(t *testing.T) {
	mod := make([]byte, 1084+2048+4)
	copy(mod[1080:], "M.K.")
	mod[1079] = 1 // jingle beyond the song length
	mod[43] = 2
	copy(mod[len(mod)-4:], "test")
	got, err := ReadMODBank(mod)
	if err != nil || string(got) != "test" {
		t.Fatal(got, err)
	}
	for _, bad := range [][]byte{nil, mod[:1083], mod[:len(mod)-1], append(mod, 0)} {
		if _, err := ReadMODBank(bad); err == nil {
			t.Fatal("accepted inconsistent MOD")
		}
	}
	if _, err := ReadAmigaBanks(make([]byte, adfSize)); err == nil {
		t.Fatal("accepted unknown disk")
	}
}

func TestSectorBoundary(t *testing.T) {
	b := make([]byte, 2*2352)
	b[15], b[2352+15] = 1, 1
	copy(b[16+2046:], "ab")
	copy(b[2352+16:], "cd")
	got, err := cdRegion(b, 0, 2046, 4)
	if err != nil || string(got) != "abcd" {
		t.Fatal(got, err)
	}
	if _, err := cdRegion(b[:2352], 0, 2046, 4); err == nil {
		t.Fatal("accepted truncated track")
	}
}

// Build a single literal followed by an overlapping two-byte copy.
func TestPowerPacker(t *testing.T) {
	d := make([]byte, 20)
	binary.BigEndian.PutUint32(d, 16)
	copy(d[4:], "PP20")
	binary.BigEndian.PutUint32(d[8:], 0x09090909)
	// One literal (0 00 01000001), length two (00), distance one
	// (000000000). Fields are read backwards starting after ten pad bits.
	d[14], d[13] = 0x40, 0x10
	d[18], d[19] = 3, 10
	got, err := unpackDreams(d, 4)
	if err != nil || string(got) != "AAA" {
		t.Fatalf("%x %v", got, err)
	}
	for _, at := range []int{-1, 0, 5, 21} {
		if _, err := unpackDreams(d, at); err == nil {
			t.Fatal("accepted bad offset", at)
		}
	}
	for _, i := range []int{3, 5, 8, 12, 16, 19} {
		b := bytes.Clone(d)
		b[i] = 0xff
		if _, err := unpackDreams(b, 4); err == nil {
			t.Fatal("accepted corrupt block", i)
		}
	}
}

func TestOriginalMedia(t *testing.T) {
	for _, tc := range []struct {
		key, dir string
		count    int
	}{
		{"PD_ADF1", "PD_DOS", 2},
		{"PD_ADF2", "PD_DOS", 4},
		{"PD_IPF1", "PD_DOS", 2},
		{"PD_IPF2", "PD_DOS", 4},
		{"PF_CD32_BIN", "PF_DOS", 6},
	} {
		t.Run(tc.key, func(t *testing.T) {
			path, dir := os.Getenv(tc.key), os.Getenv(tc.dir)
			if path == "" || dir == "" {
				t.Skip("local media not supplied")
			}
			image, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			banks, err := ReadAmigaBanks(image)
			if err != nil {
				t.Fatal(err)
			}
			if len(banks) != tc.count {
				t.Fatal("bank count", len(banks))
			}
			dos, err := ReadDOSBanks(os.DirFS(dir))
			if err != nil {
				t.Fatal(err)
			}
			for name, pcm := range banks {
				if !bytes.Equal(pcm, dos[name]) {
					t.Fatalf("%s: sample mismatch", name)
				}
				t.Logf("%s: %d bytes", name, len(pcm))
			}
		})
	}
}

func TestDOSLayouts(t *testing.T) {
	mod := make([]byte, 1084+1024+2)
	copy(mod[1080:], "M.K.")
	mod[43] = 1
	d := fstest.MapFS{}
	add := func(name string) { d[name] = &fstest.MapFile{Data: mod} }
	for _, name := range []string{"level1.mod", "LEVEL2.MOD", "LEVEL3.MOD", "LEVEL4.MOD"} {
		add(name)
	}
	if banks, err := ReadDOSBanks(d); err != nil || len(banks) != 4 {
		t.Fatal(err)
	}
	add("INTRO.MOD")
	if _, err := ReadDOSBanks(d); err == nil {
		t.Fatal("accepted incomplete front end")
	}
	add("SELECT.MOD")
	if banks, err := ReadDOSBanks(d); err != nil || len(banks) != 6 {
		t.Fatal(err)
	}
	add("LEVEL1.MOD")
	if _, err := ReadDOSBanks(d); err == nil {
		t.Fatal("accepted ambiguous case")
	}
	delete(d, "LEVEL1.MOD")
	add("TABLE1.MOD")
	if _, err := ReadDOSBanks(d); err == nil {
		t.Fatal("mixed game directories")
	}
}

func TestDeluxeSamples(t *testing.T) {
	root := os.Getenv("PD_GAME_DIR")
	if root == "" {
		t.Skip("no Deluxe data")
	}
	for _, tc := range []struct{ env, sub string }{{"PD_DOS", "DREAMS1"}, {"PD2_DOS", "DREAMS2"}} {
		t.Run(tc.sub, func(t *testing.T) {
			dir := os.Getenv(tc.env)
			if dir == "" {
				t.Skip("no standalone data")
			}
			standalone, err := ReadDOSBanks(os.DirFS(dir))
			if err != nil {
				t.Fatal(err)
			}
			dx, err := ReadDOSBanks(os.DirFS(filepath.Join(root, tc.sub)))
			if err != nil {
				t.Fatal(err)
			}
			if len(standalone) != 6 || len(dx) != 4 {
				t.Fatal("unexpected set of banks")
			}
			for role, samples := range dx {
				if !bytes.Equal(samples, standalone[role]) {
					t.Fatal(role, "samples differ")
				}
			}
		})
	}
}

func TestDreamsDiskPair(t *testing.T) {
	a, b := os.Getenv("PD_ADF1"), os.Getenv("PD_IPF2")
	if a == "" || b == "" {
		t.Skip("local Dreams disk pair not supplied")
	}
	first, err := os.ReadFile(a)
	if err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(b)
	if err != nil {
		t.Fatal(err)
	}
	banks, err := ReadDreamsBanks(second, first)
	if err != nil || len(banks) != 6 {
		t.Fatalf("mixed disk pair: %d banks, %v", len(banks), err)
	}
	if _, err := ReadDreamsBanks(first, first); err == nil {
		t.Fatal("accepted duplicate disk")
	}
}
