package tablelogic

import (
	"reflect"
	"testing"
)

func TestFlashBlinksOnThenOff(t *testing.T) {
	list := make([]Flash, 2)
	StartFlash(list, 7, 2, 0)
	StartFlash(list, 9, 1, 1)
	StartFlash(list, 5, 1, 0) // the list is full
	if FindFlash(list, 5) != nil {
		t.Fatal("full list took a lamp", list)
	}
	var got []int // lamp when lit, -lamp when dark
	for i := 0; i < 5; i++ {
		TickFlashes(list, func(lamp int, on bool) {
			if !on {
				lamp = -lamp
			}
			got = append(got, lamp)
		})
	}
	if want := []int{7, -9, 9, -7, -9, 9, 7, -9}; !reflect.DeepEqual(got, want) {
		t.Fatal(got, want)
	}
	EndFlash(list, 7)
	StartFlash(list, 5, 1, 0)
	if list[0] != (Flash{5, 0, 1}) || list[1].Lamp != 9 {
		t.Fatal("ended entry is not reused", list)
	}
}
