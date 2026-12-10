package audio

import "github.com/voobrazimoe/pinball-fantasies-native/trilogy/modplayer"

const (
	Channels      = modplayer.Channels
	BytesPerFrame = modplayer.BytesPerFrame
)

type Player = modplayer.Player

func New(m *Module) *Player { return modplayer.New(m) }

// Sound plays the named PLAND.ASM sound structure; false if unknown.
func Sound(p *Player, label string) bool {
	e, ok := Effects[label]
	if !ok {
		return false
	}
	return p.SoundEffect(e)
}

// SoundVolume is Sound at an explicit volume (SPRINGUP: charge*64/32).
func SoundVolume(p *Player, label string, volume byte) bool {
	e, ok := Effects[label]
	if !ok {
		return false
	}
	return p.SoundEffectVolume(e, volume)
}
