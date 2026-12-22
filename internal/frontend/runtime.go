package frontend

import (
	"image"
	"pinballfantasies/internal/audio"
)

// runtimeSession is an optional internal host adapter. Ordinary installations
// continue through Model and View; experimental code supplies this only by tag.
type runtimeSession interface {
	Update(Input) error
	Frame(bool) *image.RGBA
	FocusLost(bool) error
	Diagnostic() string
}

type Runtime struct {
	session     runtimeSession
	Model       *Model
	View        *View
	Intro, Menu *audio.Module
	Player      *audio.Player
	PCM         []byte
	ProfileID   string
	// ReuseFrames is for hosts that copy or present each frame before asking
	// for the next: table frames then reuse one buffer instead of allocating.
	ReuseFrames bool
}

// AudioSource identifies a continuous producer, independently of visual modes.
// Selector and selector text share the same player, including its sample phase.
func (r *Runtime) AudioSource() any {
	if r.Model.Session != nil {
		return r.Model.Session
	}
	return r.Player
}

func (r *Runtime) Frame() *image.RGBA {
	if r.session != nil {
		return r.session.Frame(false)
	}
	r.View.Reuse = r.ReuseFrames
	return r.View.Frame(r.Model)
}
func (r *Runtime) FocusLost(close bool) error {
	r.PCM = nil
	if r.session != nil {
		return r.session.FocusLost(close)
	}
	return r.Model.Update(Input{FocusLost: true, Close: close})
}
func (r *Runtime) Diagnostic() string {
	if r.session != nil {
		return r.session.Diagnostic()
	}
	return ""
}
func (r *Runtime) Update(in Input) error {
	r.PCM = nil
	if r.session != nil {
		return r.session.Update(in)
	}
	before := r.Model.Mode
	if e := r.Model.Update(in); e != nil {
		return e
	}
	m := r.Model
	if m.Suspended() || m.Mode == Quit || m.Mode == Closing {
		return nil // the launcher's text screen is silent
	}
	if m.sessionSynced {
		r.PCM = m.Session.PCM()
		return nil
	}
	if m.Mode == Playing {
		if before == Playing {
			r.PCM = m.Session.PCM()
		}
		return nil
	}
	if m.Session != nil {
		if s, ok := m.Session.(presentationAudio); ok {
			s.PresentationAudioSync()
			r.PCM = m.Session.PCM()
		}
		return nil
	}
	if before >= TableAttract && m.Mode == Selector {
		r.Player = audio.New(r.Menu)
	}
	if before >= TableAttract && m.Mode == Startup {
		r.Player = audio.New(r.Intro) // demo QUIT: the launcher restarts INTRO
	}
	r.PCM = r.Player.Render(audio.Rate / 60)
	return nil
}

// FramePresentation scopes a render-only override to this retrieval. It cannot
// affect Update, source camera arithmetic, settings writes or future sessions.
func (r *Runtime) FramePresentation(full bool) *image.RGBA {
	if r.session != nil {
		return r.session.Frame(full)
	}
	if t, ok := r.Model.Session.(playfieldOwner); ok && t.PlayfieldPhysics() != nil {
		p := t.PlayfieldPhysics()
		previous := p.PresentationFullTable
		p.PresentationFullTable = full
		defer func() { p.PresentationFullTable = previous }()
	}
	r.View.Reuse = r.ReuseFrames
	return r.View.framePresentation(r.Model, full)
}
