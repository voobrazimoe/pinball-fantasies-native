package speeddevils

import (
	"pinballfantasies/internal/audio"
	"pinballfantasies/internal/tablemusic"
	"strings"
)

var tune = tablemusic.Tune{Empty: 55, Main: 2, LastBackground: 9, Background: []string{"S_MAIN", "S_SPRING"}, Cues: programs.Cues}

func (g *Game) Cue(label string) { g.Music.Priority = 0; g.playJingle(label) }
func (g *Game) playJingle(label string) bool {
	label = strings.ToUpper(label)
	spec := g.Display.Jingle(label)
	position, accepted := g.PlayJingle(&tune, label, spec)
	if !accepted {
		g.emit("AudioRejected", label, uint64(spec.Priority))
		return false
	}
	g.emit("Music", label, uint64(position))
	return true
}

func (g *Game) audioTick() {
	g.SyncMusic(&tune, func(kind string, value uint64) {
		label := "JINGLE_HANDLER"
		if kind == "AudioComplete" {
			label = "JINGLEREADY"
		}
		g.emit(kind, label, value)
	})
}

var sounds = map[string]audio.Effect{
	"SBRICKNER":   {Sample: 22, Note: 18},
	"SBRICKUPP":   {Sample: 23, Note: 18},
	"SBUMPER":     {Sample: 24, Note: 18},
	"SFLIPPUPP":   {Sample: 25, Note: 22},
	"SRINNER":     {Sample: 26, Note: 18},
	"SNEWBALL":    {Sample: 28, Note: 18},
	"SKICKER":     {Sample: 29, Note: 18},
	"SFJADER":     {Sample: 30, Note: 18},
	"SGROP":       {Sample: 23, Note: 18},
	"SBYGEL2":     {Sample: 27, Note: 12},
	"S_TOUCH1":    {Sample: 27, Note: 14},
	"S_SCORELJUD": {Sample: 27, Note: 18},
	"S_MULTILJUD": {Sample: 27, Note: 10},
}

func (g *Game) sound(label string) {
	g.emit("Sound", label, 0)
	if g.Playback != nil {
		if s, ok := sounds[label]; ok {
			g.Playback.SoundEffect(s)
		}
	}
}

// MUSIC_TOGGLE mutates only the source main/spring entries; jingles remain active.
func (g *Game) ToggleMusic() {
	if g.SwitchMusic(&tune, g.inChute) {
		g.task(func() bool { g.Cue("S_EMPTY"); return true })
	}
}
