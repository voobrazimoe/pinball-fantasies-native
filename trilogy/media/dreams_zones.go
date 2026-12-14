package media

import (
	"encoding/binary"
	"fmt"
)

// DreamsZones contains the table's spatial trigger records by collision layer.
type DreamsZones struct {
	Floor DreamsZoneLayer  `json:"floor"`
	Ramps *DreamsZoneLayer `json:"ramps,omitempty"`
}

type DreamsZoneLayer struct {
	Events  []DreamsEventZone   `json:"events,omitempty"`
	Targets []DreamsTargetGroup `json:"targets,omitempty"`
}

type DreamsZoneBounds struct {
	Left   int `json:"left"`
	Top    int `json:"top"`
	Right  int `json:"right"`
	Bottom int `json:"bottom"`
}

// DreamsLampRef uses zero-based indices into the exported lamp groups.
type DreamsLampRef struct {
	Group int `json:"group"`
	Lamp  int `json:"lamp"`
}

// DreamsBallReset records the original ball center and signed velocities
// stored in a hold or lock event. The velocities use Amiga fixed-point units.
type DreamsBallReset struct {
	X         int   `json:"x"`
	Y         int   `json:"y"`
	VelocityX int16 `json:"velocityX"`
	VelocityY int16 `json:"velocityY"`
}

// DreamsEventZone associates bounds with the event descriptor at that
// position. Event numbers identify descriptors within a table. The
// same descriptor can be referenced by more than one zone.
type DreamsEventZone struct {
	DreamsZoneBounds
	Probe     string                `json:"probe"`
	Event     int                   `json:"event"`
	Kind      uint8                 `json:"kind"`
	Lamp      *DreamsLampRef        `json:"lamp,omitempty"`
	Reset     *DreamsBallReset      `json:"ballReset,omitempty"`
	Collision *DreamsCollisionWrite `json:"collision,omitempty"`
}

type DreamsTargetGroup struct {
	DreamsZoneBounds
	Targets []DreamsTargetZone `json:"targets"`
}

type DreamsTargetZone struct {
	DreamsZoneBounds
	Kind           uint8                 `json:"kind"`
	Lamp           *DreamsLampRef        `json:"lamp,omitempty"`
	CollisionReset *DreamsCollisionWrite `json:"collisionReset,omitempty"`
}

type dreamsZonePointers struct {
	ball, contact3, contact7, targets, gated uint32
}

// Floor followed by ramps, in table order. These are the loaded
// addresses of the rectangle lists, whose entries point to descriptors.
var dreamsADFZones = [4][2]dreamsZonePointers{
	{{0xaaac, 0xaa4c, 0xaa28, 0xaa70, 0xab24}, {}},
	{{0xa978, 0xa930, 0xa900, 0xa954, 0}, {0xaa74, 0xa948, 0xa924, 0xa96c, 0}},
	{{0xaaac, 0xaa58, 0xaa28, 0xaa7c, 0}, {0xab48, 0xaa70, 0xaa4c, 0xaaa0, 0}},
	{{0xaa4c, 0xa9f8, 0xa9c8, 0xaa1c, 0xab30}, {0xab00, 0xaa10, 0xa9ec, 0xaa40, 0xab30}},
}

var dreamsIPFZones = [4][2]dreamsZonePointers{
	{{0xa938, 0xa8d8, 0xa8b4, 0xa8fc, 0xa9b0}, {}},
	{{0xa998, 0xa950, 0xa920, 0xa974, 0}, {0xaa94, 0xa968, 0xa944, 0xa98c, 0}},
	{{0xaada, 0xaa86, 0xaa56, 0xaaaa, 0}, {0xab76, 0xaa9e, 0xaa7a, 0xaace, 0}},
	{{0xaa30, 0xa9dc, 0xa9ac, 0xaa00, 0xab14}, {0xaae4, 0xa9f4, 0xa9d0, 0xaa24, 0xab14}},
}

func readDreamsZones(block []byte, ipf bool, table int, lamps map[uint32]DreamsLampRef, layerSizes [2]int) (DreamsZones, error) {
	pointers := dreamsADFZones[table]
	if ipf {
		pointers = dreamsIPFZones[table]
	}
	eventIDs := make(map[uint32]int)
	shifts := dreamsCollisionSources[table]
	floor, err := readDreamsZoneLayer(block, pointers[0], lamps, eventIDs, shifts, layerSizes[0])
	if err != nil {
		return DreamsZones{}, fmt.Errorf("floor: %w", err)
	}
	result := DreamsZones{Floor: floor}
	if pointers[1].ball != 0 {
		ramps, err := readDreamsZoneLayer(block, pointers[1], lamps, eventIDs, shifts, layerSizes[1])
		if err != nil {
			return DreamsZones{}, fmt.Errorf("ramps: %w", err)
		}
		result.Ramps = &ramps
	}
	return result, nil
}

func readDreamsZoneLayer(block []byte, list dreamsZonePointers, lamps map[uint32]DreamsLampRef, eventIDs map[uint32]int, shifts [2]uint32, layerSize int) (DreamsZoneLayer, error) {
	var layer DreamsZoneLayer
	for _, region := range []struct {
		probe   string
		address uint32
	}{
		{"ball", list.ball}, {"contact-3", list.contact3}, {"contact-7", list.contact7}, {"sprite", list.gated},
	} {
		err := walkDreamsZoneList(block, region.address, func(bounds DreamsZoneBounds, ptr uint32) error {
			id, exists := eventIDs[ptr]
			if !exists {
				id = len(eventIDs)
				eventIDs[ptr] = id
			}
			event, err := decodeDreamsEventZone(block, ptr, bounds, region.probe, id, lamps)
			if err != nil {
				return err
			}
			if event.Probe == "ball" && event.Kind == 20 {
				event.Collision, err = readDreamsCollisionWrite(block, ptr, shifts, layerSize)
				if err != nil {
					return fmt.Errorf("event %d: %w", id, err)
				}
			}
			layer.Events = append(layer.Events, event)
			return nil
		})
		if err != nil {
			return DreamsZoneLayer{}, fmt.Errorf("%s zones: %w", region.probe, err)
		}
	}
	err := walkDreamsZoneList(block, list.targets, func(bounds DreamsZoneBounds, ptr uint32) error {
		targets, err := readDreamsTargets(block, ptr, lamps, shifts[0], layerSize)
		if err != nil {
			return err
		}
		layer.Targets = append(layer.Targets, DreamsTargetGroup{DreamsZoneBounds: bounds, Targets: targets})
		return nil
	})
	if err != nil {
		return DreamsZoneLayer{}, fmt.Errorf("target zones: %w", err)
	}
	return layer, nil
}

func decodeDreamsEventZone(block []byte, address uint32, bounds DreamsZoneBounds, probe string, id int, lamps map[uint32]DreamsLampRef) (DreamsEventZone, error) {
	data, err := dreamsTableRecord(block, address, 6)
	if err != nil {
		return DreamsEventZone{}, err
	}
	be := binary.BigEndian
	event := DreamsEventZone{
		DreamsZoneBounds: bounds,
		Probe:            probe,
		Event:            id,
		Kind:             data[0],
		Lamp:             dreamsLampRef(lamps, be.Uint32(data[2:])),
	}
	if event.Kind == 5 || event.Kind == 6 {
		reset, err := dreamsTableRecord(block, address+14, 8)
		if err != nil {
			return DreamsEventZone{}, err
		}
		event.Reset = &DreamsBallReset{
			X: int(be.Uint16(reset[4:])), Y: int(be.Uint16(reset[6:])),
			VelocityX: int16(be.Uint16(reset)), VelocityY: int16(be.Uint16(reset[2:])),
		}
	}
	return event, nil
}

func readDreamsTargets(block []byte, groupPointer uint32, lamps map[uint32]DreamsLampRef, offShift uint32, layerSize int) ([]DreamsTargetZone, error) {
	head, err := dreamsTableRecord(block, groupPointer, 4)
	if err != nil {
		return nil, err
	}
	be := binary.BigEndian
	var targets []DreamsTargetZone
	seen := make(map[uint32]bool)
	for addr := be.Uint32(head); addr != 0; {
		if seen[addr] {
			return nil, fmt.Errorf("cyclic target list")
		}
		seen[addr] = true
		rec, err := dreamsTableRecord(block, addr, 18)
		if err != nil {
			return nil, err
		}
		rect, err := decodeDreamsZoneBounds(rec[10:])
		if err != nil {
			return nil, err
		}
		target := DreamsTargetZone{
			DreamsZoneBounds: rect, Kind: rec[0], Lamp: dreamsLampRef(lamps, be.Uint32(rec[2:])),
		}
		switch target.Kind & 0x7f {
		case 1, 8:
			target.CollisionReset, err = readDreamsCollisionDescriptor(block, addr, offShift, layerSize)
			if err != nil {
				return nil, fmt.Errorf("target reset at (%d,%d): %w", rect.Left, rect.Top, err)
			}
		}
		targets = append(targets, target)
		addr = be.Uint32(rec[6:])
	}
	return targets, nil
}

func dreamsLampRef(lamps map[uint32]DreamsLampRef, address uint32) *DreamsLampRef {
	if ref, ok := lamps[address]; ok {
		return &ref
	}
	return nil
}

func walkDreamsZoneList(block []byte, start uint32, visit func(DreamsZoneBounds, uint32) error) error {
	if start == 0 {
		return nil
	}
	be := binary.BigEndian
	for addr := start; ; addr += 12 {
		word, err := dreamsTableRecord(block, addr, 2)
		if err != nil {
			return fmt.Errorf("unterminated rectangle list: %w", err)
		}
		if be.Uint16(word) == 0xffff {
			return nil
		}
		rec, err := dreamsTableRecord(block, addr, 12)
		if err != nil {
			return err
		}
		bounds, err := decodeDreamsZoneBounds(rec)
		if err != nil {
			return err
		}
		if err := visit(bounds, be.Uint32(rec[8:])); err != nil {
			return err
		}
	}
}

func decodeDreamsZoneBounds(rec []byte) (DreamsZoneBounds, error) {
	be := binary.BigEndian
	rect := DreamsZoneBounds{
		Left: int(be.Uint16(rec)), Top: int(be.Uint16(rec[2:])),
		Right: int(be.Uint16(rec[4:])), Bottom: int(be.Uint16(rec[6:])),
	}
	if rect.Left > rect.Right || rect.Top > rect.Bottom || rect.Right > dreamsPlayfieldWidth || rect.Bottom > dreamsPlayfieldHeight {
		return DreamsZoneBounds{}, fmt.Errorf("invalid table rectangle %v", rect)
	}
	return rect, nil
}
