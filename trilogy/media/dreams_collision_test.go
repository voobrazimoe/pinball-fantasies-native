package media

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestDreamsCollisionWrite(t *testing.T) {
	const descriptor = 16
	const source = 64
	const enabled = 80
	block := make([]byte, 240)
	be := binary.BigEndian
	be.PutUint32(block[10:], dreamsLoadBase+descriptor)
	be.PutUint32(block[descriptor+0x12:], dreamsLoadBase+source)
	be.PutUint32(block[descriptor+0x16:], 38)
	be.PutUint16(block[descriptor+0x1a:], 2)
	be.PutUint16(block[descriptor+0x1e:], 2<<6|1)

	copy(block[source:], []byte{1, 2, 0xff})
	copy(block[source+40:], []byte{3, 4})
	copy(block[source+enabled:], []byte{5, 6})
	copy(block[source+enabled+40:], []byte{7, 8})
	for _, tc := range []struct {
		state byte
		want  []byte
	}{{0, []byte{1, 2, 3, 4}}, {0xff, []byte{5, 6, 7, 8}}} {
		block[14] = tc.state
		write, err := readDreamsCollisionWrite(block, dreamsLoadBase, [2]uint32{0, enabled}, 80)
		if err != nil {
			t.Fatal(err)
		}
		layer := make([]byte, 80)
		if err := write.Apply(layer); err != nil {
			t.Fatal(err)
		}
		want := make([]byte, 80)
		copy(want[38:], tc.want[:2])
		copy(want[78:], tc.want[2:])
		if !bytes.Equal(layer, want) {
			t.Errorf("state %#x: wrong bytes written", tc.state)
		}
	}

	block[14] = 1
	if _, err := readDreamsCollisionWrite(block, dreamsLoadBase, [2]uint32{0, enabled}, 80); err == nil {
		t.Fatal("accepted an invalid collision state")
	}
	block[14] = 0xff
	if _, err := readDreamsCollisionWrite(block[:185], dreamsLoadBase, [2]uint32{0, enabled}, 80); err == nil {
		t.Fatal("accepted a truncated source")
	}
	if _, err := readDreamsCollisionWrite(block, dreamsLoadBase, [2]uint32{0, enabled}, 79); err == nil {
		t.Fatal("accepted a write beyond the target layer")
	}
}
