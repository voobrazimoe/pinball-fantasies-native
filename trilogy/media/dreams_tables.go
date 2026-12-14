package media

import (
	"encoding/binary"
	"fmt"
	"image"
)

// DreamsTableMedia contains the static resources extracted from a single table.
// The binary regions retain the Amiga bitplane layout documented in README.md.
type DreamsTableMedia struct {
	Playfield     *image.Paletted
	Floor         []byte
	Ramps         []byte
	BallOcclusion []byte
	RampOcclusion []byte
	BallSprite    []byte
	Serve         DreamsServePoint
	FlipperFrames []byte
	Flippers      [2]DreamsFlipper
	LampGroups    [][]DreamsLamp
	RampSwitches  []DreamsRampSwitch
	Zones         DreamsZones
}

// DreamsFlipper records the original coordinates and aligned drawing origin.
// X and Y use the table coordinate system of the Amiga records.
type DreamsFlipper struct {
	Side  string `json:"side"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	DrawX int    `json:"drawX"`
}

// DreamsServePoint is the initialized ball sprite origin on a new serve.
type DreamsServePoint struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// DreamsLamp describes an EHB overlay mask, in original group order.
// Mask bytes are MSB-first with Width/8 bytes per row. Some lamp
// records carry state without a bitmap and have a nil Mask.
type DreamsLamp struct {
	Attributes [4]byte `json:"attributes"`
	X          int     `json:"x"`
	Y          int     `json:"y"`
	Width      int     `json:"width,omitempty"`
	Height     int     `json:"height,omitempty"`
	Mask       []byte  `json:"mask,omitempty"`
}

// DreamsRampSwitch selects a collision layer within inclusive bounds.
type DreamsRampSwitch struct {
	Left   int  `json:"left"`
	Top    int  `json:"top"`
	Right  int  `json:"right"`
	Bottom int  `json:"bottom"`
	Ramp   bool `json:"ramp"`
}

type dreamsTableLayout struct {
	flippers, lamps, switches, ball int
	serve                           int
	ballState                       uint32
}

// Offsets in the uncompressed table blocks. Each disk variant loads
// the binary at $3000, which is the base of the big-endian lamp pointers.
const dreamsLoadBase = 0x3000

var dreamsADFTableLayouts = [...]dreamsTableLayout{
	{0x9d50, 0x7b9c, 0x7b90, 0xa100, 0x38dc, 0x9e1c},
	{0xa684, 0x7b04, 0x7ab0, 0xaa52, 0x383a, 0x9d5c},
	{0xa35c, 0x7bfc, 0x7ba8, 0xa6fe, 0x3828, 0x9e84},
	{0xa6de, 0x7bb4, 0x7b3c, 0xaaae, 0x3832, 0x9e18},
}

var dreamsIPFTableLayouts = [...]dreamsTableLayout{
	{0x9bbe, 0x7a28, 0x7a1c, 0x9f6e, 0x38dc, 0x9cc0},
	{0xa6a4, 0x7b24, 0x7ad0, 0xaa72, 0x3828, 0x9d7c},
	{0xa38a, 0x7c2a, 0x7bd6, 0xa72c, 0x3828, 0x9eb2},
	{0xa6d2, 0x7b98, 0x7b20, 0xaaa2, 0x3832, 0x9e04},
}

func decodeDreamsTableMedia(block []byte, ipf bool, index int) (DreamsTableMedia, error) {
	bitmap := dreamsADFPlayfields[index]
	layout := dreamsADFTableLayouts[index]
	if ipf {
		bitmap = dreamsIPFPlayfields[index]
		layout = dreamsIPFTableLayouts[index]
	}
	playfield, err := decodeDreamsPlayfield(block, bitmap)
	if err != nil {
		return DreamsTableMedia{}, err
	}
	serve, err := readDreamsServe(block, layout)
	if err != nil {
		return DreamsTableMedia{}, err
	}
	const floorBytes = 532 * dreamsPlaneRowBytes * 3
	const rampBytes = 512 * dreamsPlaneRowBytes * 3
	const occlusionBytes = 516 * dreamsPlaneRowBytes
	const flipperBytes = 9 * 43 * 64
	const ballBytes = 15 * 8
	floor := bitmap + 0x1e3c4
	ramp := floor + floorBytes
	occlusion := ramp + 4
	if index != 0 {
		occlusion += rampBytes
	}
	rampOcclusion := occlusion + occlusionBytes
	frames := rampOcclusion
	if index != 0 {
		frames += occlusionBytes
	}
	if frames > len(block)-flipperBytes || layout.ball > len(block)-ballBytes || layout.flippers > len(block)-16 {
		return DreamsTableMedia{}, fmt.Errorf("truncated collision maps or sprite data")
	}
	table := DreamsTableMedia{
		Playfield:     playfield,
		Floor:         block[floor:ramp:ramp],
		BallOcclusion: block[occlusion:rampOcclusion:rampOcclusion],
		BallSprite:    block[layout.ball : layout.ball+ballBytes : layout.ball+ballBytes],
		Serve:         serve,
		FlipperFrames: block[frames : frames+flipperBytes : frames+flipperBytes],
	}
	if index != 0 {
		table.Ramps = block[ramp : ramp+rampBytes : ramp+rampBytes]
		table.RampOcclusion = block[rampOcclusion:frames:frames]
	}
	for i, side := range []string{"left", "right"} {
		rec := block[layout.flippers+8*i:][:8]
		if rec[0] != 0x7e+byte(i) {
			return DreamsTableMedia{}, fmt.Errorf("invalid %s flipper record", side)
		}
		be := binary.BigEndian
		table.Flippers[i] = DreamsFlipper{side, int(be.Uint16(rec[2:])), int(be.Uint16(rec[4:])), int(be.Uint16(rec[6:]))}
	}
	groups, lamps, err := readDreamsLampGroups(block, layout.lamps)
	if err != nil {
		return DreamsTableMedia{}, err
	}
	table.LampGroups = groups
	table.RampSwitches, err = readDreamsRampSwitches(block, layout.switches)
	if err != nil {
		return DreamsTableMedia{}, err
	}
	table.Zones, err = readDreamsZones(block, ipf, index, lamps, [2]int{len(table.Floor), len(table.Ramps)})
	if err != nil {
		return DreamsTableMedia{}, err
	}
	return table, nil
}

func readDreamsServe(block []byte, layout dreamsTableLayout) (DreamsServePoint, error) {
	record, err := dreamsTableRecord(block, uint32(dreamsLoadBase+layout.serve), 16)
	if err != nil {
		return DreamsServePoint{}, err
	}
	be := binary.BigEndian
	// The two coordinates immediately precede the addresses of their
	// fields in the table's initialization record.
	if be.Uint16(record) != 0x33fc || be.Uint16(record[8:]) != 0x33fc ||
		be.Uint32(record[4:]) != layout.ballState || be.Uint32(record[12:]) != layout.ballState+2 {
		return DreamsServePoint{}, fmt.Errorf("invalid ball serve coordinate record")
	}
	x, y := int(be.Uint16(record[2:])), int(be.Uint16(record[10:]))
	if x >= dreamsPlayfieldWidth || y >= dreamsPlayfieldHeight {
		return DreamsServePoint{}, fmt.Errorf("ball serve point (%d,%d) outside playfield", x, y)
	}
	return DreamsServePoint{X: x, Y: y}, nil
}

func readDreamsRampSwitches(block []byte, offset int) ([]DreamsRampSwitch, error) {
	be := binary.BigEndian
	var switches []DreamsRampSwitch
	for at := offset; at <= len(block)-2; at += 12 {
		if be.Uint16(block[at:]) == 0xffff {
			return switches, nil
		}
		if at > len(block)-12 {
			break
		}
		rec := block[at : at+12]
		left, top, right, bottom := int(be.Uint16(rec)), int(be.Uint16(rec[2:])), int(be.Uint16(rec[4:])), int(be.Uint16(rec[6:]))
		code := be.Uint32(rec[8:])
		if left > right || top > bottom || (code != 0x12345678 && code != 0x87654321) {
			return nil, fmt.Errorf("invalid ramp switch record")
		}
		switches = append(switches, DreamsRampSwitch{left, top, right, bottom, code == 0x87654321})
	}
	return nil, fmt.Errorf("unterminated ramp switch list")
}
