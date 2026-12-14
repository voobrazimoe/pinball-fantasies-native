package media

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"reflect"
	"testing"
)

func TestDreamsLampChainRejectsCycles(t *testing.T) {
	block := make([]byte, 16)
	binary.BigEndian.PutUint32(block[12:], dreamsLoadBase)
	if _, err := readDreamsLampChain(block, dreamsLoadBase); err == nil {
		t.Fatal("accepted a cyclic lamp chain")
	}
}

func TestOriginalDreamsTableMedia(t *testing.T) {
	read := func(key string) []byte {
		t.Helper()
		path := os.Getenv(key)
		if path == "" {
			t.Skip("no local Dreams images")
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	aMods, aTables, err := ReadDreamsMedia(read("PD_ADF2"), read("PD_ADF1"))
	if err != nil {
		t.Fatal(err)
	}
	iMods, iTables, err := ReadDreamsMedia(read("PD_IPF1"), read("PD_IPF2"))
	if err != nil {
		t.Fatal(err)
	}
	if len(aMods) != 6 || !reflect.DeepEqual(aMods, iMods) {
		t.Fatal("combined import changed the original MODs")
	}
	want := [...]struct{ groups, masks, switches int }{
		{20, 61, 0}, {12, 50, 6}, {17, 50, 6}, {23, 69, 9},
	}
	wantZones := [...]struct{ floorEvents, rampEvents, targets int }{
		{21, 0, 14}, {25, 4, 8}, {17, 7, 5}, {19, 3, 11},
	}
	wantWrites := [4][2]int{{4, 0}, {6, 0}, {4, 2}, {2, 0}}
	wantResets := [4][2]int{{5, 0}, {8, 0}, {0, 0}, {0, 0}}
	// Located independently using the original drawing data references.
	ignitionFrames := "d6049ac814a4d291dddf46fd628597a477c5cc7f607d894be00b8d6870c5a2e5"
	sharedFrames := "91db9fe479262fa7233d8e557a9249eb7259464ff65c38d6b067e0a70c8692f3"
	for i, table := range aTables {
		if !reflect.DeepEqual(table, iTables[i]) {
			t.Errorf("table %d differs between ADF and IPF", i+1)
		}
		if got, want := table.Serve, (DreamsServePoint{X: 302, Y: 470}); got != want {
			t.Errorf("table %d serve point = %v, want %v", i+1, got, want)
		}
		rampBytes := 61440
		rampOcclusionBytes := 20640
		wantFrames := sharedFrames
		if i == 0 {
			rampBytes = 0
			rampOcclusionBytes = 0
			wantFrames = ignitionFrames
		}
		if len(table.Floor) != 63840 || len(table.Ramps) != rampBytes || len(table.BallOcclusion) != 20640 ||
			len(table.RampOcclusion) != rampOcclusionBytes || len(table.BallSprite) != 120 || len(table.FlipperFrames) != 24768 {
			t.Errorf("table %d has an unexpected region size", i+1)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(table.FlipperFrames)); got != wantFrames {
			t.Errorf("table %d has unexpected flipper frame data %s", i+1, got)
		}
		var targets, rampEvents int
		for _, group := range table.Zones.Floor.Targets {
			for _, target := range group.Targets {
				if target.Lamp == nil {
					t.Errorf("table %d target at %v is missing its lamp reference", i+1, target.DreamsZoneBounds)
				}
				targets++
			}
		}
		if ramps := table.Zones.Ramps; ramps != nil {
			rampEvents = len(ramps.Events)
		}
		zones := struct{ floorEvents, rampEvents, targets int }{len(table.Zones.Floor.Events), rampEvents, targets}
		if zones != wantZones[i] {
			t.Errorf("table %d zones = %v, want %v", i+1, zones, wantZones[i])
		}
		for layer, zoneLayer := range []*DreamsZoneLayer{&table.Zones.Floor, table.Zones.Ramps} {
			events := make(map[int]bool)
			resets := 0
			if zoneLayer != nil {
				for _, event := range zoneLayer.Events {
					if event.Collision != nil {
						events[event.Event] = true
					}
				}
				for _, group := range zoneLayer.Targets {
					for _, target := range group.Targets {
						if target.CollisionReset != nil {
							resets++
						}
					}
				}
			}
			if got, want := len(events), wantWrites[i][layer]; got != want {
				t.Errorf("table %d layer %d: %d collision events, want %d", i+1, layer, got, want)
			}
			if want := wantResets[i][layer]; resets != want {
				t.Errorf("table %d layer %d: %d collision resets, want %d", i+1, layer, resets, want)
			}
		}
		masks := 0
		for _, group := range table.LampGroups {
			for _, lamp := range group {
				if len(lamp.Mask) > 0 {
					masks++
				}
			}
		}
		got := struct{ groups, masks, switches int }{len(table.LampGroups), masks, len(table.RampSwitches)}
		if got != want[i] {
			t.Errorf("table %d has %v groups, masks, switches, want %v", i+1, got, want[i])
		}
	}
	nightmareRamp := aTables[3].Zones.Ramps
	if nightmareRamp == nil || len(nightmareRamp.Events) == 0 || nightmareRamp.Events[0].Reset == nil {
		t.Fatal("missing Nightmare ramp ball reset")
	}
	if got, want := *nightmareRamp.Events[0].Reset, (DreamsBallReset{X: 248, Y: 12, VelocityX: -3200, VelocityY: 100}); got != want {
		t.Errorf("Nightmare ramp reset = %+v, want %+v", got, want)
	}
}
