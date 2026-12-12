package media

import (
	"encoding/binary"
	"errors"
)

var errPacked = errors.New("invalid or truncated Dreams PowerPacker block")

// PowerPacker consumes bits from the end, low bit first within each
// byte, with the most significant bit of each field arriving first.
type reverseBits struct {
	data []byte
	left int
}

func (r *reverseBits) read(n int) (int, error) {
	if n > r.left {
		return 0, errPacked
	}
	value := 0
	for range n {
		r.left--
		bit := (r.data[r.left/8] >> (7 - r.left%8)) & 1
		value = value<<1 | int(bit)
	}
	return value, nil
}

// A full field continues the count in another field of the same width.
func (r *reverseBits) count(n int) (int, error) {
	total := 0
	for {
		field, err := r.read(n)
		if err != nil {
			return 0, err
		}
		total += field
		if field != (1<<n)-1 {
			return total, nil
		}
	}
}

// unpackDreams decodes the PP20 variant on the two Dreams disks.
// Both input and output are bounded by one double-density ADF.
func unpackDreams(disk []byte, at int) ([]byte, error) {
	if at < 4 || at > len(disk)-12 {
		return nil, errPacked
	}
	size := int(binary.BigEndian.Uint32(disk[at-4 : at]))
	if size < 12 || size > len(disk)-at {
		return nil, errPacked
	}
	b := disk[at : at+size]
	if string(b[:4]) != "PP20" || binary.BigEndian.Uint32(b[4:8]) != 0x09090909 {
		return nil, errPacked
	}
	footer := binary.BigEndian.Uint32(b[size-4:])
	pos, skip := int(footer>>8), int(footer&255)
	if pos <= 0 || pos > adfSize || skip > 31 {
		return nil, errPacked
	}
	bits := reverseBits{b[8 : size-4], (size-12)*8 - skip}
	out := make([]byte, pos)
	for pos > 0 {
		match, err := bits.read(1)
		if err != nil {
			return nil, err
		}
		if match == 0 {
			n, err := bits.count(2)
			if err != nil || n+1 > pos {
				return nil, errPacked
			}
			for range n + 1 {
				value, err := bits.read(8)
				if err != nil {
					return nil, err
				}
				pos--
				out[pos] = byte(value)
			}
			if pos == 0 {
				break
			}
		}
		code, err := bits.read(2)
		if err != nil {
			return nil, err
		}
		width := 9
		if code == 3 {
			wide, err := bits.read(1)
			if err != nil {
				return nil, err
			}
			if wide == 0 {
				width = 7
			}
		}
		distance, err := bits.read(width)
		if err != nil || distance >= len(out)-pos {
			return nil, errPacked
		}
		length := code + 2
		if code == 3 {
			extra, err := bits.count(3)
			if err != nil {
				return nil, err
			}
			length += extra
		}
		if length > pos {
			return nil, errPacked
		}
		// Matches can overlap, so the newly produced bytes are addressable.
		for range length {
			pos--
			out[pos] = out[pos+distance+1]
		}
	}
	return out, nil
}
