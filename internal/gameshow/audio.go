package gameshow

import (
	"pinballfantasies/internal/audio"
	"pinballfantasies/internal/tablemusic"
	"strings"
)

var tune = tablemusic.Tune{Empty: 55, Main: 1, LastBackground: 6, Background: []string{"S_MAIN", "S_SPRING"}, Cues: programs.Cues}

func (g *Game) Cue(label string) {
	g.Music.Priority = 0
	g.playJingle(label)
	if strings.ToUpper(label) == "S_NOHIGH" {
		g.Music.ReturnPosition = 9
	}
}
func (g *Game) playJingle(label string) bool {
	label = strings.ToUpper(label)
	spec := g.Display.Jingle(label)
	position, accepted := g.PlayJingle(&tune, label, spec)
	if !accepted {
		return false
	}
	g.emit("Music", label, uint64(position))
	return true
}
func (g *Game) audioTick() {
	g.SyncMusic(&tune, func(kind string, value uint64) { g.emit(kind, "JINGLE_HANDLER", value) })
}
func (g *Game) soundSpec(label string) audio.Effect {
	b := g.Display.Content.Texts[label]
	return audio.Effect{Sample: int(b[0]), Note: int(b[1])}
}
func (g *Game) sound(label string) {
	g.emit("Sound", label, 0)
	if g.Playback != nil {
		g.Playback.SoundEffect(g.soundSpec(label))
	}
}
func (g *Game) ToggleMusic() {
	if g.SwitchMusic(&tune, g.inChute) {
		g.task(func() bool { g.Cue("S_EMPTY"); return true })
	}
}

func (g *Game) soundVolume(label string, volume uint8) {
	g.emit("Sound", label, uint64(volume))
	if g.Playback != nil {
		g.Playback.SoundEffectVolume(g.soundSpec(label), volume)
	}
}
