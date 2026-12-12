package datalayout

import "testing"

func TestDemoClosingRecord(t *testing.T) {
	if _, err := DemoClosingMessage(); err != nil {
		t.Fatal(err)
	}
	changed := append([]byte(nil), demoClosing...)
	changed[0] ^= 1
	for _, b := range [][]byte{nil, changed, demoClosing[1:], append(changed, 0)} {
		if _, err := decodeClosing(b); err == nil {
			t.Fatal("invalid closing record accepted")
		}
	}
}
