// Package media reads verified sample banks from the player's own game
// media. A bank contains instrument PCM only. Song orders, patterns,
// graphics and an executable game installation are separate concerns.
package media

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

const adfSize = 80 * 2 * 11 * 512

// Banks maps DOS module stems (INTRO, SELECT, LEVEL1 etc.) to contiguous
// signed 8-bit sample data. A disk may contain only part of a game.
type Banks map[string][]byte

// ReadAmigaBanks recognizes either original Dreams ADF or the first
// raw BIN track of Fantasies CD32 (Europe). Require a known layout
// before reading offsets. Return only the verified sample regions.
func ReadAmigaBanks(image []byte) (Banks, error) {
	var regions []region
	cd := false
	switch fmt.Sprintf("%x", sha256.Sum256(image)) {
	case "7b0687001c9c74c023b33fd7ba6920c99ccfd89e6150890ec2948063b82c47ac":
		regions = dreamsIntro
	case "a5b42aee394285fac10e56ac177ca5ab344acb4a44e3b4f8942e1a77b600c035":
		regions = dreamsTables
	case "fcef87b78aa21a49e99158572d7328d9681df3ff7c9a696cafe6108dec81faae":
		regions = fantasiesCD
		cd = true
	default:
		return nil, fmt.Errorf("unknown Amiga disk or CD32 data track")
	}
	result := make(Banks, len(regions))
	for _, r := range regions {
		var data []byte
		var err error
		if cd {
			data, err = cdRegion(image, r.block, r.offset, r.size)
		} else {
			src := image
			if r.block != 0 {
				src, err = unpackDreams(image, r.block)
			}
			if err == nil {
				if r.offset+r.size > len(src) {
					return nil, fmt.Errorf("%s sample bank out of bounds", r.role)
				}
				data = bytes.Clone(src[r.offset : r.offset+r.size])
			}
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", r.role, err)
		}
		if fmt.Sprintf("%x", sha256.Sum256(data)) != r.sha {
			return nil, fmt.Errorf("%s sample bank mismatch", r.role)
		}
		result[r.role] = data
	}
	return result, nil
}

// CD32 stores 2048 payload bytes after each 16-byte Mode 1 header.
// Skip the error-correction tail when advancing to the next sector.
func cdRegion(track []byte, lba, offset, size int) ([]byte, error) {
	result := make([]byte, 0, size)
	for len(result) < size {
		sector := (lba + offset/2048) * 2352
		if sector+2352 > len(track) || track[sector+15] != 1 {
			return nil, fmt.Errorf("invalid Mode 1 sector")
		}
		skip := offset % 2048
		n := min(2048-skip, size-len(result))
		start := sector + 16 + skip
		result = append(result, track[start:start+n]...)
		offset += n
	}
	return result, nil
}

// ReadMODBank returns just the instrument bytes of a four-channel DOS
// MOD. Use all 128 orders, including any jingle positions past the song
// length. Fantasies INTRO omits 11 silent slots and ends with a checksum.
func ReadMODBank(mod []byte) ([]byte, error) {
	if len(mod) < 1084 || string(mod[1080:1084]) != "M.K." {
		return nil, fmt.Errorf("expected a four-channel M.K. module")
	}
	patterns := 0
	for _, order := range mod[952:1080] {
		patterns = max(patterns, int(order)+1)
	}
	start := 1084 + 1024*patterns
	total, silent := 0, 0
	for i := range 31 {
		n := 2 * int(binary.BigEndian.Uint16(mod[42+30*i:]))
		total += n
		if i >= 20 && n == 2 {
			silent += n
		}
	}
	if start+total == len(mod) {
		return bytes.Clone(mod[start:]), nil
	}
	if silent == 22 && start+total-silent+2 == len(mod) {
		data := mod[start : len(mod)-2]
		if fmt.Sprintf("%x", sha256.Sum256(data)) == fantasiesCD[0].sha {
			return bytes.Clone(data), nil
		}
	}
	return nil, fmt.Errorf("inconsistent MOD pattern or sample lengths")
}
