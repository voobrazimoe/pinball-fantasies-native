package stones

import (
	"pinballfantasies/internal/audio"
	"pinballfantasies/internal/tablemusic"
	"strings"
)

var tune = tablemusic.Tune{Empty: 52, Main: 1, LastBackground: 9, Background: []string{"S_MAIN", "S_SPRING", "S_SPRING1"}, Cues: programs.Cues}

func (g *Game) Cue(l string) {
	g.Music.Priority = 0
	g.playJingle(l)
	if strings.ToUpper(l) == "S_NOHIGH" {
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
func (g *Game) soundSpec(l string) audio.Effect {
	b := g.Display.Content.Texts[l]
	return audio.Effect{Sample: int(b[0]), Note: int(b[1])}
}
func (g *Game) sound(l string) {
	g.emit("Sound", l, 0)
	if g.Playback != nil {
		if l == "S_TOUCH1" {
			g.Playback.SoundEffectVolume(g.soundSpec(l), 40)
		} else {
			g.Playback.SoundEffect(g.soundSpec(l))
		}
	}
}
func (g *Game) ToggleMusic() {
	if g.SwitchMusic(&tune, g.inChute) {
		g.task(func() bool { g.Cue("S_EMPTY"); return true })
	}
}
