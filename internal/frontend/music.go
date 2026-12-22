package frontend

import (
	"pinballfantasies/internal/settings"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/music"
)

// cycleMusic is M: music and jingles, jingles only, effects only. The
// session's music option (background off) is where it starts.
func (m *Model) cycleMusic() {
	g, ok := m.Session.(interface {
		ToggleMusic()
		MusicDisabled() bool
		MuteMusic(bool)
		MusicMuted() bool
	})
	if !ok {
		return
	}
	cur := music.All
	if g.MusicMuted() {
		cur = music.Effects
	} else if g.MusicDisabled() {
		cur = music.Jingles
	}
	next := cur.Next()
	if next.Background() == g.MusicDisabled() {
		g.ToggleMusic()
	}
	g.MuteMusic(!next.JinglesOn())
	m.MusicMode = next
	m.MusicPicks++
}

// SessionConfig snapshots persistent settings while preserving MUSIC_TOGGLE
// across another game within the loaded table program. Reload from INTRO has
// no session and restores the persisted S_IM byte.
func (m *Model) SessionConfig() settings.Config {
	c := m.Settings
	if live, ok := m.Session.(musicReporter); ok {
		c.Music = 0
		if live.MusicDisabled() {
			c.Music = 1
		}
	}
	return c
}
