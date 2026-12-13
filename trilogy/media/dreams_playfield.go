package media

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
)

const (
	dreamsPlayfieldWidth  = 320
	dreamsPlayfieldHeight = 512
	dreamsPlaneRowBytes   = dreamsPlayfieldWidth / 8
	dreamsPlayfieldPlanes = 6
	dreamsPaletteBytes    = 32 * 2
)

// Bitmap offsets within the decompressed Disk 2 table blocks, in table
// order. Immediately before each bitmap are its 32 RGB444 color words.
var dreamsADFPlayfields = [...]int{0x3461a, 0x28334, 0x29e8a, 0x280a4}
var dreamsIPFPlayfields = [...]int{0x34488, 0x28354, 0x29eb8, 0x28098}

// ReadDreamsPlayfields reads the four static playfields from a supported
// Pinball Dreams Disk 2. The order is Ignition, Steel Wheel, Beat Box,
// Nightmare. Each image has the original palette, including half-bright
// colors. The hardware sprites and animated overlays are separate assets.
func ReadDreamsPlayfields(imageBytes []byte) ([4]*image.Paletted, error) {
	var result [4]*image.Paletted
	disk, ok := dreamsDisks[fingerprint(imageBytes)]
	if !ok || disk.number != 2 {
		return result, fmt.Errorf("expected a supported Pinball Dreams Disk 2")
	}
	data, err := disk.payload(imageBytes)
	if err != nil {
		return result, err
	}
	offsets := dreamsADFPlayfields
	if disk.ipf {
		offsets = dreamsIPFPlayfields
	}
	for i, offset := range offsets {
		entry := disk.regions[i]
		block, err := unpackDreams(data, entry.block)
		if err != nil {
			return [4]*image.Paletted{}, fmt.Errorf("%s playfield block: %w", entry.role, err)
		}
		result[i], err = decodeDreamsPlayfield(block, offset)
		if err != nil {
			return [4]*image.Paletted{}, fmt.Errorf("%s: %w", entry.role, err)
		}
	}
	return result, nil
}

func decodeDreamsPlayfield(block []byte, bitmapStart int) (*image.Paletted, error) {
	const rowBytes = dreamsPlaneRowBytes * dreamsPlayfieldPlanes
	const bitmapBytes = rowBytes * dreamsPlayfieldHeight
	if bitmapStart < dreamsPaletteBytes || bitmapStart > len(block)-bitmapBytes {
		return nil, fmt.Errorf("truncated playfield or palette")
	}
	palette := make(color.Palette, 64)
	words := block[bitmapStart-dreamsPaletteBytes : bitmapStart]
	for i := range 32 {
		word := binary.BigEndian.Uint16(words[2*i:])
		r, g, b := uint8(word>>8)&15, uint8(word>>4)&15, uint8(word)&15
		palette[i] = color.RGBA{R: 17 * r, G: 17 * g, B: 17 * b, A: 255}
		palette[32+i] = color.RGBA{R: 17 * (r >> 1), G: 17 * (g >> 1), B: 17 * (b >> 1), A: 255}
	}
	img := image.NewPaletted(image.Rect(0, 0, dreamsPlayfieldWidth, dreamsPlayfieldHeight), palette)
	for y := range dreamsPlayfieldHeight {
		row := block[bitmapStart+y*rowBytes:][:rowBytes]
		pixels := img.Pix[y*img.Stride:][:dreamsPlayfieldWidth]
		for plane := range dreamsPlayfieldPlanes {
			for x, bits := range row[plane*dreamsPlaneRowBytes:][:dreamsPlaneRowBytes] {
				for bit := range 8 {
					pixels[8*x+bit] |= (bits >> (7 - bit) & 1) << plane
				}
			}
		}
	}
	return img, nil
}
