package media

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"os"
	"testing"
)

func TestDreamsPlayfieldBitplanes(t *testing.T) {
	const stride = dreamsPlaneRowBytes * dreamsPlayfieldPlanes
	block := make([]byte, dreamsPaletteBytes+stride*dreamsPlayfieldHeight)
	block[2], block[3] = 0x0f, 0x93
	pixels := block[dreamsPaletteBytes:]
	pixels[0] = 0x80
	pixels[5*dreamsPlaneRowBytes] = 0x80
	pixels[stride+2*dreamsPlaneRowBytes+1] = 1
	pixels[len(pixels)-1] = 1
	img, err := decodeDreamsPlayfield(block, dreamsPaletteBytes)
	if err != nil {
		t.Fatal(err)
	}
	if img.ColorIndexAt(0, 0) != 33 || img.ColorIndexAt(15, 1) != 4 || img.ColorIndexAt(319, 511) != 32 {
		t.Fatal("incorrect bit, plane or scanline order")
	}
	if got, want := img.Palette[33], (color.RGBA{R: 119, G: 68, B: 17, A: 255}); got != want {
		t.Fatalf("half-bright color = %v, want %v", got, want)
	}
	if _, err := decodeDreamsPlayfield(block[:len(block)-1], dreamsPaletteBytes); err == nil {
		t.Fatal("accepted a truncated final scanline")
	}
}

func TestOriginalDreamsPlayfields(t *testing.T) {
	want := [...]string{
		"9890bb64cf5cd4588d783bdd76c8bbdf917fd748baafa15919e5e475b27efd2c",
		"3550e158773aa2736967cd117eb172dc23ee1df15472d5499caaac555dde6487",
		"516e5ebe26b9b8b1928d4fd3daebfb72e3fbf6d58d624afa3a691f346aec12c0",
		"dd3c61d3454f09477d03097543b95fff66d35d98784e647d53aa3214c8c8c7f8",
	}
	for _, key := range []string{"PD_ADF2", "PD_IPF2"} {
		t.Run(key, func(t *testing.T) {
			path := os.Getenv(key)
			if path == "" {
				t.Skip("no local Dreams Disk 2")
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			tables, err := ReadDreamsPlayfields(data)
			if err != nil {
				t.Fatal(err)
			}
			for i, table := range tables {
				if table.Bounds() != image.Rect(0, 0, 320, 512) || len(table.Palette) != 64 {
					t.Fatalf("table %d: got %v and %d colors", i+1, table.Bounds(), len(table.Palette))
				}
				h := sha256.New()
				h.Write(table.Pix)
				for _, c := range table.Palette {
					r, g, b, _ := c.RGBA()
					h.Write([]byte{byte(r), byte(g), byte(b)})
				}
				if got := fmt.Sprintf("%x", h.Sum(nil)); got != want[i] {
					t.Errorf("table %d: got %s, want %s", i+1, got, want[i])
				}
			}
		})
	}
}
