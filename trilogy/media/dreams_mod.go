package media

import (
	"encoding/binary"
	"fmt"
)

const modHeaderBytes = 1084
const modPatternBytes = 64 * 4 * 4

// ReadDreamsModules extracts the original song orders, events and
// instruments from the two verified 1992 Dreams floppy disks. It writes
// standard four-channel MOD records in memory, playable independently
// of the game's music driver. Supply one of each disk in either order.
func ReadDreamsModules(a, b []byte) (map[string][]byte, error) {
	first, second, err := identifyDreamsPair(a, b)
	if err != nil {
		return nil, err
	}
	modules := make(map[string][]byte, 6)
	for i, disk := range [2]dreamsDisk{first, second} {
		data, err := disk.payload([2][]byte{a, b}[i])
		if err != nil {
			return nil, err
		}
		for j, r := range disk.regions {
			src := data
			if r.block != 0 {
				src, err = unpackDreams(data, r.block)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", r.role, err)
				}
			}
			end := r.offset + r.size
			if end > len(src) || fingerprint(src[r.offset:end]) != r.sha {
				return nil, fmt.Errorf("%s sample bank mismatch", r.role)
			}
			start := disk.moduleStarts[j]
			mod, err := decodeDreamsModule(r.role, src[start:end], r.offset-start)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", r.role, err)
			}
			modules[r.role] = mod
		}
	}
	return modules, nil
}

// The disk records omit title and sample names. They have a big-endian
// instrument count and offsets for orders, patterns and sample data.
// Eight-byte instrument headers and 16-bit pattern offsets come next.
func decodeDreamsModule(name string, data []byte, sampleOffset int) ([]byte, error) {
	const songHeader = 14
	if len(data) < songHeader {
		return nil, fmt.Errorf("truncated packed module")
	}
	be := binary.BigEndian
	instruments := int(be.Uint16(data))
	orders := int(be.Uint32(data[2:6]))
	patterns := int(be.Uint32(data[6:10]))
	pcm := int(be.Uint32(data[10:14]))
	offsets := songHeader + 8*instruments
	if instruments < 1 || instruments > 31 || orders < offsets+2 || patterns <= orders || pcm < patterns ||
		pcm != sampleOffset || pcm > len(data) || data[patterns-1] != 0xff ||
		patterns-orders-1 < 1 || patterns-orders-1 > 128 || (orders-offsets)%2 != 0 {
		return nil, fmt.Errorf("invalid packed module layout")
	}
	count := (orders - offsets) / 2
	if count > 128 {
		return nil, fmt.Errorf("too many packed patterns")
	}
	largest := 0
	for _, order := range data[orders : patterns-1] {
		largest = max(largest, int(order))
	}
	if largest+1 != count || int(be.Uint16(data[offsets:])) != patterns {
		return nil, fmt.Errorf("invalid packed order list")
	}
	mod := make([]byte, modHeaderBytes+modPatternBytes*count+len(data)-pcm)
	copy(mod[:20], name)
	copy(mod[952:], data[orders:patterns-1])
	mod[950], mod[951] = byte(patterns-orders-1), 0x7f
	copy(mod[1080:], "M.K.")
	total := 0
	for i := range 31 {
		dst := mod[42+30*i:][:8]
		if i >= instruments {
			be.PutUint16(dst[6:], 1)
			continue
		}
		instrument := data[songHeader+i*8:][:8]
		words := int(be.Uint16(instrument))
		loopStart, loopLength := int(be.Uint16(instrument[4:])), int(be.Uint16(instrument[6:]))
		if instrument[2] > 15 || instrument[3] > 64 || loopLength > 1 && loopStart+loopLength > words {
			return nil, fmt.Errorf("invalid packed instrument %d", i+1)
		}
		total += 2 * words
		copy(dst, instrument)
	}
	if total != len(data)-pcm {
		return nil, fmt.Errorf("packed sample lengths do not match")
	}
	for i := range count {
		start := int(be.Uint16(data[offsets+i*2:]))
		end := pcm
		if i+1 < count {
			end = int(be.Uint16(data[offsets+(i+1)*2:]))
		}
		if start < patterns || start >= end || end > pcm {
			return nil, fmt.Errorf("invalid offset for pattern %d", i)
		}
		out := mod[modHeaderBytes+i*modPatternBytes:][:modPatternBytes]
		if err := expandDreamsPattern(data[start:end], out, instruments); err != nil {
			return nil, fmt.Errorf("pattern %d: %w", i, err)
		}
	}
	copy(mod[modHeaderBytes+count*modPatternBytes:], data[pcm:])
	return mod, nil
}

var dreamsPeriods = [...]uint16{0, 856, 808, 762, 720, 678, 640, 604, 570, 538, 508, 480, 453, 428, 404, 381, 360, 339, 320, 302, 285, 269, 254, 240, 226, 214, 202, 190, 180, 170, 160, 151, 143, 135, 127, 120, 113}

// FF represents an empty channel event. Other events encode the sample,
// note and effect in one word. The high bit announces a parameter byte.
// A position jump or pattern break can end a pattern early.
func expandDreamsPattern(in, out []byte, instruments int) error {
	clear(out)
	cells := 0
	for len(in) > 0 && cells < 256 {
		cell := out[cells*4:][:4]
		cells++
		if in[0] == 0xff {
			in = in[1:]
			continue
		}
		if len(in) < 2 {
			return fmt.Errorf("truncated note")
		}
		w := binary.BigEndian.Uint16(in)
		in = in[2:]
		instrument, note := int(w>>10&31), int(w>>4&63)
		if instrument > instruments || note >= len(dreamsPeriods) {
			return fmt.Errorf("invalid note or instrument")
		}
		period := dreamsPeriods[note]
		cell[0], cell[1], cell[2] = byte(instrument&16)|byte(period>>8), byte(period), byte((instrument&15)<<4)|byte(w&15)
		if w&0x8000 != 0 {
			if len(in) == 0 {
				return fmt.Errorf("truncated effect parameter")
			}
			cell[3] = in[0]
			in = in[1:]
		}
	}
	if len(in) > 1 || len(in) == 1 && in[0] != 0 {
		return fmt.Errorf("unexpected bytes after the pattern")
	}
	if cells < 256 {
		if cells < 4 || cells%4 != 0 {
			return fmt.Errorf("incomplete pattern row")
		}
		for i := cells - 4; i < cells; i++ {
			if effect := out[4*i+2] & 15; effect == 0xb || effect == 0xd {
				return nil
			}
		}
		return fmt.Errorf("incomplete pattern without a jump or break")
	}
	return nil
}
