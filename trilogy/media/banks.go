// Package media imports verified sound data from the player's own
// game media. It can extract sample banks and unpack Dreams modules.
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

type dreamsDisk struct {
	number       int
	ipf          bool
	regions      []region
	moduleStarts []int
}

var dreamsDisks = map[string]dreamsDisk{
	"7b0687001c9c74c023b33fd7ba6920c99ccfd89e6150890ec2948063b82c47ac": {1, false, dreamsIntro, []int{0x17536, 0x1240}},
	"a5b42aee394285fac10e56ac177ca5ab344acb4a44e3b4f8942e1a77b600c035": {2, false, dreamsTables, []int{0xa280, 0xabd2, 0xa87e, 0xac2e}},
	"aa934435efcd226d73892746d34f7d240825cf0d8030e7db214389a1a6dea6e4": {1, true, dreamsIPFIntro, []int{0x17026, 0x1240}},
	"195377c341a7a33e303c4a217ad4e9c2ff30cc8fe9293d55670aac973ea7cb83": {2, true, dreamsIPFTables, []int{0xa0ee, 0xabf2, 0xa8ac, 0xac22}},
}

func fingerprint(image []byte) string { return fmt.Sprintf("%x", sha256.Sum256(image)) }

// ReadAmigaBanks reads original sample regions from a known Dreams ADF
// or IPF, or the first raw BIN track of Fantasies CD32 (Europe).
func ReadAmigaBanks(image []byte) (Banks, error) {
	sha := fingerprint(image)
	if disk, ok := dreamsDisks[sha]; ok {
		return disk.read(image)
	}
	if sha == "fcef87b78aa21a49e99158572d7328d9681df3ff7c9a696cafe6108dec81faae" {
		return readBanks(image, fantasiesCD, true)
	}
	return nil, fmt.Errorf("unknown Amiga disk or CD32 data track")
}

// ReadDreamsBanks requires one copy of each original Dreams disk. The
// disks may be supplied in either order and may be ADF or IPF.
func ReadDreamsBanks(a, b []byte) (Banks, error) {
	first, second, err := identifyDreamsPair(a, b)
	if err != nil {
		return nil, err
	}
	result, err := first.read(a)
	if err != nil {
		return nil, err
	}
	remaining, err := second.read(b)
	if err != nil {
		return nil, err
	}
	for name, bank := range remaining {
		result[name] = bank
	}
	return result, nil
}

func identifyDreamsPair(a, b []byte) (dreamsDisk, dreamsDisk, error) {
	first, ok := dreamsDisks[fingerprint(a)]
	if !ok {
		return dreamsDisk{}, dreamsDisk{}, fmt.Errorf("unrecognized first Dreams disk")
	}
	second, ok := dreamsDisks[fingerprint(b)]
	if !ok {
		return dreamsDisk{}, dreamsDisk{}, fmt.Errorf("unrecognized second Dreams disk")
	}
	if first.number == second.number {
		return dreamsDisk{}, dreamsDisk{}, fmt.Errorf("need Dreams disk 1 and disk 2, got disk %d twice", first.number)
	}
	return first, second, nil
}

func (d dreamsDisk) payload(image []byte) ([]byte, error) {
	if d.ipf {
		return readDreamsIPF(image)
	}
	return image, nil
}

func (d dreamsDisk) read(image []byte) (Banks, error) {
	data, err := d.payload(image)
	if err != nil {
		return nil, err
	}
	return readBanks(data, d.regions, false)
}

func readBanks(image []byte, regions []region, cd bool) (Banks, error) {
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
