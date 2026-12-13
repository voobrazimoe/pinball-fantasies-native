package media

import (
	"bytes"
	"os"
	"testing"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/modplayer"
)

func TestExpandDreamsPattern(t *testing.T) {
	packed := []byte{0x88, 0xdf, 0x07, 0xff, 0xff, 0x00, 0x0d}
	pattern := make([]byte, modPatternBytes)
	if err := expandDreamsPattern(packed, pattern, 2); err != nil {
		t.Fatal(err)
	}
	if want := []byte{1, 0xac, 0x2f, 7, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0x0d, 0}; !bytes.Equal(pattern[:16], want) {
		t.Fatalf("first row %x", pattern[:16])
	}
	if !bytes.Equal(pattern[16:], make([]byte, modPatternBytes-16)) {
		t.Fatal("short pattern did not end in silence")
	}
	for _, bad := range [][]byte{{0x88, 0xdf}, {0x88, 0xdf, 0x07, 0xff, 0xff, 0xff}, packed[:len(packed)-1]} {
		if err := expandDreamsPattern(bad, pattern, 2); err == nil {
			t.Fatalf("accepted malformed pattern %x", bad)
		}
	}
}

func TestOriginalDreamsModules(t *testing.T) {
	read := func(key string) []byte {
		path := os.Getenv(key)
		if path == "" {
			t.Skip("no local Dreams images")
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	a, b := read("PD_ADF1"), read("PD_ADF2")
	adf, err := ReadDreamsModules(a, b)
	if err != nil {
		t.Fatal(err)
	}
	ipf, err := ReadDreamsModules(read("PD_IPF2"), read("PD_IPF1"))
	if err != nil {
		t.Fatal(err)
	}
	banks, err := ReadDreamsBanks(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if len(adf) != 6 || len(ipf) != 6 {
		t.Fatalf("module count %d (ADF), %d (IPF)", len(adf), len(ipf))
	}
	for _, song := range []struct {
		name             string
		orders, patterns int
	}{
		{"INTRO", 49, 52}, {"SELECT", 23, 23}, {"LEVEL1", 55, 55},
		{"LEVEL2", 62, 63}, {"LEVEL3", 49, 49}, {"LEVEL4", 65, 64},
	} {
		t.Run(song.name, func(t *testing.T) {
			data := adf[song.name]
			if !bytes.Equal(data, ipf[song.name]) {
				t.Fatal("ADF and IPF modules differ")
			}
			samples, err := ReadMODBank(data)
			if err != nil || !bytes.Equal(samples, banks[song.name]) {
				t.Fatalf("sample bank mismatch: %v", err)
			}
			mod, err := modplayer.Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if mod.Length != song.orders || len(mod.Patterns) != song.patterns {
				t.Fatalf("song has %d orders and %d patterns", mod.Length, len(mod.Patterns))
			}
			pcm := modplayer.New(mod).Render(3 * modplayer.Rate)
			if bytes.Equal(pcm, make([]byte, len(pcm))) {
				t.Fatal("rendered only silence")
			}
		})
	}
}
