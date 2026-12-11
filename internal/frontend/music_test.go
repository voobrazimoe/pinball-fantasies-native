package frontend

import (
	"testing"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/music"
)

type musicSession struct {
	Session
	off, muted bool
	toggles    int
}

func (s *musicSession) ToggleMusic()        { s.off = !s.off; s.toggles++ }
func (s *musicSession) MusicDisabled() bool { return s.off }
func (s *musicSession) MuteMusic(on bool)   { s.muted = on }
func (s *musicSession) MusicMuted() bool    { return s.muted }

// M cycles music and jingles, jingles only, effects only.
func TestMusicCycle(t *testing.T) {
	s := &musicSession{}
	m := &Model{Session: s}
	want := []struct {
		mode       music.Mode
		off, muted bool
	}{{music.Jingles, true, false}, {music.Effects, true, true}, {music.All, false, false}}
	for i, w := range want {
		m.cycleMusic()
		if m.MusicMode != w.mode || s.off != w.off || s.muted != w.muted || m.MusicPicks != i+1 {
			t.Fatalf("press %d: mode %v off %v muted %v", i+1, m.MusicMode, s.off, s.muted)
		}
	}
	if s.toggles != 2 {
		t.Fatalf("background toggled %d times, want 2", s.toggles)
	}
	// with the music option off the session starts at jingles only
	s = &musicSession{off: true}
	m = &Model{Session: s}
	if m.cycleMusic(); m.MusicMode != music.Effects {
		t.Fatalf("from the option's jingles only M gives %v", m.MusicMode)
	}
}
