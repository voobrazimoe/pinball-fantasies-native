package tablelogic

// Flash is one entry of a table's list of blinking lamps. Lamp 0 is a free
// entry: DOS lamp numbers start at one.
type Flash struct{ Lamp, Counter, Speed uint8 }

// StartFlash puts lamp in the first free entry. A full list drops it, as DOS
// does.
func StartFlash(list []Flash, lamp, speed int, counter uint8) {
	for i := range list {
		if list[i].Lamp == 0 {
			list[i] = Flash{uint8(lamp), counter, uint8(speed)}
			return
		}
	}
}

func EndFlash(list []Flash, lamp int) {
	if f := FindFlash(list, lamp); f != nil {
		*f = Flash{}
	}
}

func FindFlash(list []Flash, lamp int) *Flash {
	for i := range list {
		if int(list[i].Lamp) == lamp {
			return &list[i]
		}
	}
	return nil
}

// TickFlashes advances every blinking lamp by one sync: on for Speed syncs,
// then off for as many.
func TickFlashes(list []Flash, set func(lamp int, on bool)) {
	for i := range list {
		f := &list[i]
		if f.Lamp == 0 {
			continue
		}
		if f.Counter == 2*f.Speed {
			f.Counter = 0
		}
		if f.Counter == 0 {
			set(int(f.Lamp), true)
		} else if f.Counter == f.Speed {
			set(int(f.Lamp), false)
		}
		f.Counter++
	}
}
