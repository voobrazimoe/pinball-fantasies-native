package source

import (
	"pinballfantasies/internal/frontend"
	"pinballfantasies/internal/gameplay"
	"reflect"
	"testing"
)

func TestJournalReplaysEveryInputInOrder(t *testing.T) {
	inputs := []frontend.Input{
		{},
		{Gameplay: gameplay.Controls{Left: true}},
		{Gameplay: gameplay.Controls{Left: true}},
		{Gameplay: gameplay.Controls{Left: true}},
		{Gameplay: gameplay.Controls{Right: true, Down: true, Tilt: true, Release: true, MouseFire: true, MouseY: -17, TouchSet: true, TouchTarget: 32}},
		{Keys: []frontend.Key{frontend.F3, frontend.Enter}},
		{FocusLost: true, Close: true},
		{Left: true, Right: true, Down: true, Release: true, Tilt: true},
		{},
	}
	var j Journal
	for _, in := range inputs {
		j.Record(in)
	}
	if j.Ticks != uint64(len(inputs)) {
		t.Fatal("ticks", j.Ticks)
	}
	var got []frontend.Input
	var again Journal
	if err := again.Replay(j.Bytes(), func(in frontend.Input) error { got = append(got, in); return nil }); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, inputs) {
		t.Fatalf("replayed\n%+v\nwant\n%+v", got, inputs)
	}
	if string(again.Bytes()) != string(j.Bytes()) {
		t.Fatal("replay did not continue the journal")
	}
	if err := again.Replay([]byte{1, 200}, func(frontend.Input) error { return nil }); err == nil {
		t.Fatal("damaged journal accepted")
	}
}
