// Package tablemusic plays a table's module: the jingle clock, the music
// option and the M key's mute. Which module positions are background music is
// the table's own data, given as a Tune.
package tablemusic

import (
	"pinballfantasies/internal/audio"
	"pinballfantasies/internal/tablelogic"
	"slices"
)

// Tune describes a table's module.
type Tune struct {
	// Empty is the silent position played instead of background music.
	Empty uint8
	// Main is the main music's first position. The spring music is at 0.
	Main uint8
	// LastBackground ends the positions 0..LastBackground that hold the
	// spring music and every main-music segment.
	LastBackground uint8
	// Background names the jingles that start background music.
	Background []string
	Cues       map[string]tablelogic.CueSpec
}

// State is embedded in a table's game.
type State struct {
	Music    tablelogic.MusicClock
	Playback *audio.Player // nil without sound
	AudioPCM []byte
	MusicOff bool // the music option: no background, jingles stay
	muted    bool // M: effects only
}

// AttachAudio adds playback. The game's timing never depends on it.
func (s *State) AttachAudio(m *audio.Module) {
	s.Playback = audio.New(m)
	s.Playback.MusicOff = s.muted
	if s.Music.Active {
		s.Playback.Force(int(s.Music.Position))
	}
	s.Playback.Jump = func(next int) int {
		if s.Music.JumpCount == 1 {
			return int(s.Music.ReturnPosition)
		}
		return next
	}
}

// PlayJingle starts a jingle unless one of higher priority is playing. It
// returns the position played.
func (s *State) PlayJingle(t *Tune, label string, spec tablelogic.JingleSpec) (position uint8, accepted bool) {
	if s.MusicOff && slices.Contains(t.Background, label) {
		spec.Position = t.Empty
	}
	if !s.Music.Play(spec, t.Empty, t.Cues) {
		return spec.Position, false
	}
	s.muteReturn(t)
	if s.Playback != nil {
		s.Playback.Force(int(spec.Position))
	}
	return spec.Position, true
}

// SyncMusic advances the module and the jingle clock by one 71 Hz sync.
func (s *State) SyncMusic(t *Tune, emit func(kind string, value uint64)) {
	s.muteReturn(t)
	if s.Playback != nil {
		s.AudioPCM = s.Playback.Sync()
	}
	s.Music.Sync(t.Cues, emit)
}

// muteReturn also applies the music option to returns saved by jingles and
// to overrides from rule scripts.
func (s *State) muteReturn(t *Tune) {
	if s.MusicOff && s.Music.ReturnPosition <= t.LastBackground {
		s.Music.ReturnPosition = t.Empty
	}
}

// SwitchMusic is the source MUSIC_TOGGLE. It reports whether the background
// is playing now, so the table must cue its empty jingle.
func (s *State) SwitchMusic(t *Tune, inChute bool) (stopBackground bool) {
	s.MusicOff = !s.MusicOff
	if s.MusicOff {
		s.Music.ReturnPosition = t.Empty
		return s.Music.Position <= t.LastBackground
	}
	s.Music.ReturnPosition = t.Main
	if inChute {
		s.Music.ReturnPosition = 0
	}
	if s.Music.JumpCount < 1 {
		s.Music.JumpCount = 1
	}
	return false
}

// MuteMusic silences every note of the music module, jingles too (the M
// key's "effects only"); the game's effects still play.
func (s *State) MuteMusic(on bool) {
	s.muted = on
	if s.Playback != nil {
		s.Playback.MusicOff = on
	}
}

func (s *State) MusicMuted() bool    { return s.muted }
func (s *State) MusicDisabled() bool { return s.MusicOff }
func (s *State) PCM() []byte         { return s.AudioPCM }
