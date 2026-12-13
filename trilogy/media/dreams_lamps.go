package media

import (
	"encoding/binary"
	"fmt"
)

// The light group table contains pointers to list heads. Each entry
// in a chain is a 16-byte record plus an optional blitter mask header.
func readDreamsLampGroups(block []byte, offset int) ([][]DreamsLamp, map[uint32]DreamsLampRef, error) {
	be := binary.BigEndian
	var groups [][]DreamsLamp
	refs := make(map[uint32]DreamsLampRef)
	for at := offset; at <= len(block)-4; at += 4 {
		head := be.Uint32(block[at:])
		if head == 0xffffffff {
			return groups, refs, nil
		}
		link, err := dreamsTableRecord(block, head, 4)
		if err != nil {
			return nil, nil, fmt.Errorf("lamp group: %w", err)
		}
		chain, err := readDreamsLampChain(block, be.Uint32(link))
		if err != nil {
			return nil, nil, err
		}
		group := make([]DreamsLamp, len(chain))
		for i, node := range chain {
			group[i] = node.lamp
			if _, exists := refs[node.address]; !exists {
				refs[node.address] = DreamsLampRef{Group: len(groups), Lamp: i}
			}
		}
		groups = append(groups, group)
	}
	return nil, nil, fmt.Errorf("unterminated lamp group table")
}

type dreamsLampNode struct {
	address uint32
	lamp    DreamsLamp
}

func readDreamsLampChain(block []byte, head uint32) ([]dreamsLampNode, error) {
	be := binary.BigEndian
	var group []dreamsLampNode
	seen := make(map[uint32]bool)
	for addr := head; addr != 0; {
		if seen[addr] {
			return nil, fmt.Errorf("cyclic lamp chain")
		}
		seen[addr] = true
		rec, err := dreamsTableRecord(block, addr, 16)
		if err != nil {
			return nil, fmt.Errorf("lamp: %w", err)
		}
		lamp := DreamsLamp{
			Attributes: [4]byte(rec[:4]),
			X:          int(be.Uint16(rec[4:])),
			Y:          int(be.Uint16(rec[6:])),
		}
		if mask := be.Uint32(rec[8:]); mask != 0 {
			hdr, err := dreamsTableRecord(block, mask, 8)
			if err != nil {
				return nil, fmt.Errorf("lamp mask header: %w", err)
			}
			stride, size := int(be.Uint16(hdr)), int(be.Uint16(hdr[2:]))
			lamp.Width, lamp.Height = 16*(size&63), size>>6
			if stride == 0 || 8*stride != lamp.Width || lamp.Height == 0 {
				return nil, fmt.Errorf("invalid lamp mask dimensions")
			}
			lamp.Mask, err = dreamsTableRecord(block, be.Uint32(hdr[4:]), stride*lamp.Height)
			if err != nil {
				return nil, fmt.Errorf("lamp mask: %w", err)
			}
		}
		group = append(group, dreamsLampNode{address: addr, lamp: lamp})
		addr = be.Uint32(rec[12:])
	}
	return group, nil
}

func dreamsTableRecord(block []byte, address uint32, size int) ([]byte, error) {
	if address < dreamsLoadBase || uint64(address-dreamsLoadBase)+uint64(size) > uint64(len(block)) {
		return nil, fmt.Errorf("record at %#x is outside the table block", address)
	}
	start := int(address - dreamsLoadBase)
	end := start + size
	return block[start:end:end], nil
}
