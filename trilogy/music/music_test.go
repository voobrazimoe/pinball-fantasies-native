package music

import "testing"

func TestCycle(t *testing.T) {
	m := All
	seen := map[Mode]bool{}
	for i := 0; i < 3; i++ {
		seen[m] = true
		if p, ok := Parse(m.String()); !ok || p != m {
			t.Fatalf("%v does not parse back", m)
		}
		m = m.Next()
	}
	if m != All || len(seen) != 3 {
		t.Fatal("M does not cycle through three modes")
	}
	if !All.Background() || Jingles.Background() || !Jingles.JinglesOn() || Effects.JinglesOn() {
		t.Fatal("wrong mode meaning")
	}
}
