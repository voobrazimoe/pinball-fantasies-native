// Package source owns deterministic progression, with no window or device API.
package source

import (
	"image"
	"pinballfantasies/internal/frontend"
	"pinballfantasies/internal/gameplay"
	"time"
)

// Runner advances every due source tick. Now must return monotonic source time.
// A PCM sink is called for each tick before returning to host presentation.
type Runner struct {
	Runtime          *frontend.Runtime
	Now              func() time.Time
	Next             time.Time
	Ticks            uint64
	Done, Suspended  bool
	input            frontend.Input
	resumeAfterFocus bool
	mouseFireNext    bool
	// Journal, when set, records every input handed to the runtime.
	Journal *Journal
}

// maxLag is the longest host delay that is caught up tick by tick. After a
// longer one, such as the computer sleeping with the game in front, the game
// goes on from where it stopped instead of playing the lost time at once.
const maxLag = 2 * time.Second

func New(r *frontend.Runtime, now func() time.Time) *Runner {
	return &Runner{Runtime: r, Now: now, Next: now()}
}
func (r *Runner) Frame() *image.RGBA { return r.Runtime.Frame() }

// Submit replaces held state and accumulates edges until a source tick consumes
// them. Hosts may poll between ticks without losing short presses or motion.
func (r *Runner) Submit(in frontend.Input) {
	if in.FocusLost {
		r.input = frontend.Input{FocusLost: true, Close: in.Close || r.input.Close}
		r.mouseFireNext = false
		return
	}
	if r.Suspended {
		if in.Close {
			r.input.Close = true
		}
		return
	}
	r.input.Gameplay.Left = in.Gameplay.Left
	r.input.Gameplay.Right = in.Gameplay.Right
	r.input.Gameplay.Down = in.Gameplay.Down
	r.input.Gameplay.Tilt = in.Gameplay.Tilt
	r.input.Gameplay.Release = r.input.Gameplay.Release || in.Gameplay.Release
	r.input.Gameplay.MouseFire = r.input.Gameplay.MouseFire || in.Gameplay.MouseFire
	r.input.Gameplay.MouseY += in.Gameplay.MouseY
	if in.Gameplay.TouchSet {
		r.input.Gameplay.TouchSet = true
		r.input.Gameplay.TouchTarget = in.Gameplay.TouchTarget
	}
	r.input.Keys = append(r.input.Keys, in.Keys...)
	r.input.Close = r.input.Close || in.Close
}

// Suspend releases controls without touching game or tracker state. Desktop
// focus loss separately submits FocusLost to retain its existing pause request.
func (r *Runner) Suspend() {
	r.Suspended = true
	r.input = frontend.Input{}
	r.mouseFireNext = false
	r.resumeAfterFocus = false
}

// LoseFocus applies the existing pause request immediately, without advancing
// source or tracker time, then clears all pending controls. Resume re-anchors.
func (r *Runner) LoseFocus() error {
	if err := r.pauseForFocus(false); err != nil {
		return err
	}
	r.Suspend()
	return nil
}
func (r *Runner) pauseForFocus(close bool) error {
	r.Runtime.PCM = nil
	if r.Journal != nil {
		r.Journal.Record(frontend.Input{FocusLost: true, Close: close})
	}
	return r.Runtime.FocusLost(close)
}

// update hands one tick's input to the runtime, recording it first.
func (r *Runner) update(in frontend.Input) error {
	if r.Journal != nil {
		r.Journal.Record(in)
	}
	return r.Runtime.Update(in)
}

// Apply replays one recorded input exactly as Advance or LoseFocus handed it
// to the runtime.
func (r *Runner) Apply(in frontend.Input) error {
	if in.FocusLost {
		r.Runtime.PCM = nil
		return r.Runtime.FocusLost(in.Close)
	}
	if err := r.Runtime.Update(in); err != nil {
		return err
	}
	r.Ticks++
	r.Done = r.Runtime.Model.Mode == frontend.Quit
	return nil
}

func (r *Runner) Resume() {
	if r.input.FocusLost {
		r.resumeAfterFocus = true
		return
	}
	if !r.Suspended {
		return
	}
	r.Suspended = false
	r.input = frontend.Input{}
	r.Next = r.Now()
}

// Advance polls input per due tick and submits all PCM, even after a slow host
// frame. Cadence uses the mode BEFORE Update, exactly like the DOS host loop.
func (r *Runner) Advance(poll func(), pcm func([]byte) error) error {
	if r.Done {
		return nil
	}
	if r.Suspended {
		if r.input.Close {
			if err := r.update(frontend.Input{Close: true}); err != nil {
				return err
			}
			r.Done = true
		}
		return nil
	}
	if now := r.Now(); now.Sub(r.Next) > maxLag {
		r.Next = now
	}
	for !r.Now().Before(r.Next) {
		if poll != nil {
			poll()
		}
		if r.Suspended || r.Done {
			return nil
		}
		hz := r.Runtime.Model.Hz()
		in := r.input
		// SPRINGSTEEN installs SPRINGUP for the following source task, after its
		// mouse adjustment and SPRINGIT have run. Keep this edge out of host time.
		fire := in.Gameplay.MouseFire
		in.Gameplay.MouseFire = r.mouseFireNext
		r.mouseFireNext = fire
		if in.FocusLost {
			in = frontend.Input{FocusLost: true, Close: in.Close}
		}
		held := in.Gameplay
		r.input = frontend.Input{Gameplay: gameplay.Controls{Left: held.Left, Right: held.Right, Down: held.Down, Tilt: held.Tilt}}
		if in.FocusLost {
			r.input = frontend.Input{}
		}
		if in.FocusLost {
			// Apply the desktop pause request without rendering INTRO PCM or moving
			// tracker phase just because a lifecycle notification arrived.
			if err := r.pauseForFocus(in.Close); err != nil {
				return err
			}
		} else if err := r.update(in); err != nil {
			return err
		}
		if !in.FocusLost {
			r.Ticks++
		}
		r.Next = r.Next.Add(time.Second / time.Duration(hz))
		r.Done = r.Runtime.Model.Mode == frontend.Quit
		if in.FocusLost {
			if r.resumeAfterFocus {
				r.input = frontend.Input{}
				r.Next = r.Now().Add(time.Second / time.Duration(hz))
				r.resumeAfterFocus = false
			} else {
				r.Suspend()
			}
		}
		if pcm != nil {
			if err := pcm(r.Runtime.PCM); err != nil {
				return err
			}
		}
		if r.Done || r.Suspended {
			return nil
		}
	}
	return nil
}
