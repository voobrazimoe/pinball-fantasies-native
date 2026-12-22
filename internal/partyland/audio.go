package partyland

import (
	"pinballfantasies/internal/audio"
	"pinballfantasies/internal/tablemusic"
	"strings"
)

var tune = tablemusic.Tune{Empty: 62, Main: 1, LastBackground: 5, Background: []string{"S_MAIN", "S_SPRING"}, Cues: timing.Cues}

// MOD control-flow remains the gameplay clock; optional sample rendering consumes
// the same rational interval without consulting a device.
// PF5 static SDR evidence establishes B-row entry, but exact game-relative phase
// remains unknown; the PF4.5 convention is retained. Deterministic
// callbacks run before electronics at the first 71 Hz boundary after the cue.
func (g *Game) audioTick() {
	g.SyncMusic(&tune, func(kind string, value uint64) {
		label := "JINGLE_HANDLER"
		if kind == "AudioComplete" {
			label = "JINGLEREADY"
		}
		g.emit(kind, label, value)
	})
}
func (g *Game) playJingle(label string) bool {
	spec := g.Display.Jingle(label)
	position, accepted := g.PlayJingle(&tune, strings.ToUpper(label), spec)
	if !accepted {
		g.emit("AudioRejected", label, uint64(spec.Priority))
		return false
	}
	g.emit("Music", label, uint64(position))
	return true
}

func (g *Game) music(label string) { g.playJingle(label) }

func (g *Game) sound(label string) {
	g.emit("Sound", label, 0)
	if g.Playback != nil {
		audio.Sound(g.Playback, label)
	}
}

// MUSIC_TOGGLE mutates only the source main/spring entries; jingles remain active.
func (g *Game) ToggleMusic() {
	if g.SwitchMusic(&tune, g.inChute) {
		g.task(func() bool { g.Cue("S_EMPTY"); return true })
	}
}
