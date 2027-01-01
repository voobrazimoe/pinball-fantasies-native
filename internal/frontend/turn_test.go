package frontend

import (
	"testing"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"

	"pinballfantasies/internal/settings"
)

func TestTurnBringsTheWholeTable(t *testing.T) {
	m := &Model{Settings: settings.Config{ScrollMode: settings.ScrollHard}, TurnAvailable: true}
	check := func(turn hostabi.Turn, scroll settings.ScrollMode) {
		t.Helper()
		if m.DisplayTurn() != turn || m.Settings.ScrollMode != scroll {
			t.Fatalf("turn %v, scroll %d; not %v, %d", m.DisplayTurn(), m.Settings.ScrollMode, turn, scroll)
		}
	}
	m.turnKey(TurnSelect)
	check(hostabi.TurnRight, settings.ScrollOff)
	m.turnKey(TurnSelect)
	check(hostabi.TurnLeft, settings.ScrollOff)
	m.turnKey(TurnSelect)
	check(hostabi.TurnNone, settings.ScrollHard)
	m.Settings.ScrollMode = settings.ScrollOff // chosen before
	for range 3 {
		m.nextTurn()
	}
	check(hostabi.TurnNone, settings.ScrollOff)
	m.nextTurn()
	m.TurnAvailable = false
	check(hostabi.TurnNone, settings.ScrollOff)
}

func TestTurnOption(t *testing.T) {
	m := &Model{Mode: Options, OptionTick: 60}
	for _, crt := range []bool{false, true} {
		m.CRTAvailable, m.TurnAvailable = crt, false
		without := m.optionSaveRow()
		m.TurnAvailable = true
		if m.optionSaveRow() != without+1 || m.optionFields()[without] != turnField {
			t.Fatal("ROTATE is not the last row", m.optionFields())
		}
		m.OptionRow, m.Settings.Turn = without, 0
		if m.optionsKey(Enter); m.DisplayTurn() != hostabi.TurnRight {
			t.Fatal("ROTATE does not turn the picture")
		}
	}
}

// Every row fits into the picture, 240 lines with letters of 14, and leaves a
// margin below.
func TestOptionsFit(t *testing.T) {
	for _, on := range []bool{false, true} {
		m := &Model{Mode: Options, CRTAvailable: on, TurnAvailable: on}
		if y := m.optionY(m.optionSaveRow()); y+14 > 228 {
			t.Fatal("SAVE AND EXIT is cut off", on, y)
		}
	}
}
