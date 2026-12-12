package hostabi

import "testing"

type plungerCore struct {
	Core
	pulls []int32
}

func (c *plungerCore) PlungerDelta(d int32) { c.pulls = append(c.pulls, d) }

type pointerCore struct {
	plungerCore
	x, y int32
}

func (c *pointerCore) MouseDelta(dx, dy int32) { c.x += dx; c.y += dy }

func TestMouseDelta(t *testing.T) {
	var pointer pointerCore
	MouseDelta(&pointer, 12, 0)
	MouseDelta(&pointer, -3, 7)
	if pointer.x != 9 || pointer.y != 7 || len(pointer.pulls) != 0 {
		t.Fatalf("pointer (%d,%d), pulls %v", pointer.x, pointer.y, pointer.pulls)
	}

	var plunger plungerCore
	MouseDelta(&plunger, 12, 0)
	MouseDelta(&plunger, 4, -8)
	if len(plunger.pulls) != 1 || plunger.pulls[0] != -8 {
		t.Fatalf("pulls %v", plunger.pulls)
	}
}
