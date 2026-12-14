package media

import (
	"encoding/binary"
	"fmt"
)

// DreamsCollisionWrite replaces Width consecutive bytes in each successive
// 40-byte plane row, starting at Offset in the selected collision layer.
// Data packs those replacement rows without padding.
type DreamsCollisionWrite struct {
	Offset int    `json:"offset"`
	Width  int    `json:"width"`
	Data   []byte `json:"data"`
}

// Validate checks that the write fits a collision layer of the given size.
func (w DreamsCollisionWrite) Validate(size int) error {
	if w.Width <= 0 || w.Width > dreamsPlaneRowBytes || w.Width%2 != 0 ||
		w.Offset < 0 || w.Offset%2 != 0 || w.Offset%dreamsPlaneRowBytes+w.Width > dreamsPlaneRowBytes ||
		len(w.Data) == 0 || len(w.Data)%w.Width != 0 {
		return fmt.Errorf("invalid collision write at %d with width %d and %d bytes", w.Offset, w.Width, len(w.Data))
	}
	if size < w.Width || w.Offset > size-w.Width ||
		len(w.Data)/w.Width-1 > (size-w.Width-w.Offset)/dreamsPlaneRowBytes {
		return fmt.Errorf("collision write at %d exceeds %d-byte layer", w.Offset, size)
	}
	return nil
}

// Apply copies the replacement bytes into the collision layer.
func (w DreamsCollisionWrite) Apply(layer []byte) error {
	if err := w.Validate(len(layer)); err != nil {
		return err
	}
	for row := range len(w.Data) / w.Width {
		dst, src := w.Offset+row*dreamsPlaneRowBytes, row*w.Width
		copy(layer[dst:dst+w.Width], w.Data[src:src+w.Width])
	}
	return nil
}

// Off and on source displacements used by the collision blit, in table order.
// Both verified releases use the same displacements within each table.
var dreamsCollisionSources = [4][2]uint32{
	{0x280, 0xa00},
	{0x280, 0xa78},
	{0x410, 0x1040},
	{0x280, 0xa78},
}

func readDreamsCollisionWrite(block []byte, event uint32, shifts [2]uint32, layerSize int) (*DreamsCollisionWrite, error) {
	link, err := dreamsTableRecord(block, event, 15)
	if err != nil {
		return nil, err
	}
	be := binary.BigEndian
	address := be.Uint32(link[10:])
	if address == 0 {
		return nil, nil
	}
	shift := shifts[0]
	switch link[14] {
	case 0:
	case 0xff:
		shift = shifts[1]
	default:
		return nil, fmt.Errorf("invalid collision write state %#x", link[14])
	}
	return readDreamsCollisionDescriptor(block, address, shift, layerSize)
}

func readDreamsCollisionDescriptor(block []byte, address, shift uint32, layerSize int) (*DreamsCollisionWrite, error) {
	descriptor, err := dreamsTableRecord(block, address, 0x20)
	if err != nil {
		return nil, err
	}
	be := binary.BigEndian
	source := be.Uint32(descriptor[0x12:])
	offset := int(be.Uint32(descriptor[0x16:]))
	width := int(be.Uint16(descriptor[0x1a:]))
	blitSize := int(be.Uint16(descriptor[0x1e:]))
	rows := blitSize >> 6
	if width == 0 || width > dreamsPlaneRowBytes || width != 2*(blitSize&63) || rows == 0 ||
		source%2 != 0 || source > ^uint32(0)-shift {
		return nil, fmt.Errorf("invalid collision blit at %#x", address)
	}
	data, err := dreamsTableRecord(block, source+shift, (rows-1)*dreamsPlaneRowBytes+width)
	if err != nil {
		return nil, err
	}
	write := &DreamsCollisionWrite{Offset: offset, Width: width, Data: make([]byte, rows*width)}
	if err := write.Validate(layerSize); err != nil {
		return nil, err
	}
	for row := range rows {
		copy(write.Data[row*width:], data[row*dreamsPlaneRowBytes:][:width])
	}
	return write, nil
}
