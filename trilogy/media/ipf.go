package media

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"slices"
)

// CAPS encoder 1 saves the already MFM-decoded words as bytes. Dreams'
// custom game tracks follow sync 448a448a with an XOR checksum and
// 0x1862 bytes whose nibbles are stored in swapped order. The AmigaDOS
// boot tracks and empty tracks do not form part of this data stream.
// Format reference: keirf/disk-utilities, libdisk/format/amiga/pinball_dreams.c.
const dreamsTrackBytes = 0x1862
const dreamsTrackCount = 140

type ipfImage struct{ track, key uint32 }

func readDreamsIPF(file []byte) ([]byte, error) {
	var images []ipfImage
	tracks := map[uint32][]byte{}
	var encoder uint32
	for len(file) != 0 {
		if len(file) < 12 {
			return nil, fmt.Errorf("truncated IPF header")
		}
		size := binary.BigEndian.Uint32(file[4:8])
		if size < 12 || size > uint32(len(file)) {
			return nil, fmt.Errorf("invalid IPF record size")
		}
		record := file[:size]
		body := record[12:]
		file = file[size:]
		checksum := crc32.Update(0, crc32.IEEETable, record[:8])
		checksum = crc32.Update(checksum, crc32.IEEETable, []byte{0, 0, 0, 0})
		checksum = crc32.Update(checksum, crc32.IEEETable, body)
		if checksum != binary.BigEndian.Uint32(record[8:12]) {
			return nil, fmt.Errorf("invalid IPF record checksum")
		}
		switch string(record[:4]) {
		case "CAPS":
		case "INFO":
			if len(body) != 84 {
				return nil, fmt.Errorf("invalid IPF disk info")
			}
			encoder = binary.BigEndian.Uint32(body[4:8])
		case "IMGE":
			if len(body) != 68 {
				return nil, fmt.Errorf("invalid IPF image record")
			}
			if binary.BigEndian.Uint32(body[40:44]) != 1 {
				continue
			}
			cylinder, head := binary.BigEndian.Uint32(body[:4]), binary.BigEndian.Uint32(body[4:8])
			if cylinder >= 84 || head >= 2 {
				return nil, fmt.Errorf("invalid IPF track number")
			}
			images = append(images, ipfImage{2*cylinder + head, binary.BigEndian.Uint32(body[52:56])})
		case "DATA":
			if len(body) != 16 {
				return nil, fmt.Errorf("invalid IPF data record")
			}
			n := binary.BigEndian.Uint32(body[:4])
			if n > uint32(len(file)) || binary.BigEndian.Uint32(body[4:8]) != 8*n {
				return nil, fmt.Errorf("invalid IPF data length")
			}
			data := file[:n]
			file = file[n:]
			if crc32.ChecksumIEEE(data) != binary.BigEndian.Uint32(body[8:12]) {
				return nil, fmt.Errorf("invalid IPF data checksum")
			}
			key := binary.BigEndian.Uint32(body[12:16])
			if _, found := tracks[key]; found {
				return nil, fmt.Errorf("duplicate IPF data key %d", key)
			}
			tracks[key] = data
		default:
			return nil, fmt.Errorf("unsupported IPF record %q", record[:4])
		}
	}
	if encoder != 1 || len(images) != dreamsTrackCount {
		return nil, fmt.Errorf("unexpected Dreams IPF track layout")
	}
	slices.SortFunc(images, func(a, b ipfImage) int { return int(a.track) - int(b.track) })
	stream := make([]byte, 0, dreamsTrackCount*dreamsTrackBytes)
	for i, img := range images {
		if i > 0 && images[i-1].track == img.track {
			return nil, fmt.Errorf("duplicate IPF track %d", img.track)
		}
		decoded, err := decodeDreamsTrack(tracks[img.key])
		if err != nil {
			return nil, fmt.Errorf("Dreams IPF track %d: %w", img.track, err)
		}
		stream = append(stream, decoded...)
	}
	return stream, nil
}

func decodeDreamsTrack(data []byte) ([]byte, error) {
	if len(data) < 32 || binary.BigEndian.Uint32(data[16:20]) != 1 || binary.BigEndian.Uint32(data[20:24]) != 0 {
		return nil, fmt.Errorf("unsupported block encoding")
	}
	offset := binary.BigEndian.Uint32(data[28:32])
	if offset < 32 || offset >= uint32(len(data)) {
		return nil, fmt.Errorf("invalid data stream offset")
	}
	data = data[offset:]
	var sync, tail, found bool
	var decoded []byte
	for len(data) > 0 && data[0] != 0 {
		header := data[0]
		data = data[1:]
		width := int(header >> 5)
		if width > 4 || width > len(data) {
			return nil, fmt.Errorf("invalid data field length")
		}
		size := uint32(0)
		for _, b := range data[:width] {
			size = size*256 + uint32(b)
		}
		data = data[width:]
		if size > uint32(len(data)) {
			return nil, fmt.Errorf("truncated data field")
		}
		field := data[:size]
		data = data[size:]
		switch header & 31 {
		case 1:
			switch string(field) {
			case "\x44\x8a\x44\x8a":
				sync = true
			case "\x44\x89\x44\x89", "\x44\x89\x44\x88":
				tail = found
			}
		case 2:
			if !sync || found || len(field) != 4+dreamsTrackBytes {
				return nil, fmt.Errorf("unexpected game payload")
			}
			body := field[4:]
			expected := binary.BigEndian.Uint32(field[:4])
			var sum uint32
			decoded = make([]byte, len(body))
			for i, b := range body {
				sum ^= uint32(b) << uint(8*(1-i%2))
				decoded[i] = b>>4 | b<<4
			}
			if sum != expected {
				return nil, fmt.Errorf("invalid game track checksum")
			}
			found = true
		case 3: // MFM splice padding
		default:
			return nil, fmt.Errorf("unsupported data stream field")
		}
	}
	if !tail || len(data) == 0 {
		return nil, fmt.Errorf("missing end of game track")
	}
	return decoded, nil
}
