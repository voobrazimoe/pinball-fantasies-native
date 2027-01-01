package engine

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"pinballfantasies/internal/frontend"
	"pinballfantasies/internal/settings"
	"pinballfantasies/internal/source"
	"time"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/modplayer"
)

// A suspend snapshot keeps a game in progress when the system ends the app
// while it is in the background, as Android does. It is not a save: it is
// written only when the app loses focus during a game, removed as soon as the
// app comes back or the next launch reads it, so it can be used once and
// never takes a game back in time.
//
// The game is deterministic, so the snapshot is the input the runtime has
// received since launch plus the stored settings and high scores it started
// with. The next launch replays it silently and checks that it reached the
// same state before showing the paused game.

// SnapshotName is the snapshot's file in the state directory.
const SnapshotName = "suspended-game.pfs"

const snapshotVersion = 1

// maxSnapshotTicks bounds the replay at a next launch: three hours of input.
const maxSnapshotTicks = 3 * 3600 * 71

type snapshotOrigin struct {
	Profile  string
	Demo     bool
	Settings settings.Config
	Scores   [4]frontend.Scores
}

type snapshotFile struct {
	Version     int
	Origin      snapshotOrigin
	CRT         bool
	Turn        bool
	RunnerTicks uint64
	Hash        []byte
	Journal     []byte
}

type snapshots struct {
	dir    string
	origin snapshotOrigin
}

func originOf(rt *frontend.Runtime) snapshotOrigin {
	m := rt.Model
	return snapshotOrigin{Profile: rt.ProfileID, Demo: m.Demo, Settings: m.Settings, Scores: m.Scores}
}

func (s *snapshots) path() string { return filepath.Join(s.dir, SnapshotName) }

func (s *snapshots) remove() {
	if err := os.Remove(s.path()); err != nil && !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(os.Stderr, "could not remove suspended game:", err)
	}
}

// inProgress reports a game that a restart would lose: play, pause, and the
// game over and high-score entry that follow it.
func inProgress(m *frontend.Model) bool {
	switch m.Mode {
	case frontend.Playing, frontend.Paused, frontend.GameEnd, frontend.Initials, frontend.EntryWait:
		return true
	case frontend.QuitQuestion:
		return m.ReturnMode == frontend.Playing
	}
	return false
}

// EnableSnapshots starts recording input for suspend snapshots in dir and
// restores a game the previous process left suspended there. Call it before
// the first Advance. load must give a fresh runtime for the same data; it is
// used only when a snapshot cannot be restored into this engine's runtime.
func (e *Engine) EnableSnapshots(dir string, load func() (*frontend.Runtime, error)) error {
	if e.runner.Ticks != 0 || e.runner.Journal != nil {
		return errors.New("snapshots must be enabled before the first tick")
	}
	e.snapshots = &snapshots{dir: dir, origin: originOf(e.runner.Runtime)}
	e.runner.Journal = &source.Journal{}
	data, err := os.ReadFile(e.snapshots.path())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	// The snapshot is single-use, whether or not it restores.
	e.snapshots.remove()
	if err == nil {
		err = e.restore(data)
	}
	if err == nil {
		return nil
	}
	fmt.Fprintln(os.Stderr, "suspended game not restored:", err)
	rt, lerr := load()
	if lerr != nil {
		return lerr
	}
	e.adopt(rt, &source.Journal{}, 0)
	e.snapshots.origin = originOf(rt)
	return nil
}

// restore replays a snapshot into the engine's own, still untouched runtime.
func (e *Engine) restore(data []byte) error {
	var f snapshotFile
	if err := gob.NewDecoder(bytes.NewReader(data)).Decode(&f); err != nil {
		return err
	}
	if f.Version != snapshotVersion {
		return fmt.Errorf("snapshot version %d", f.Version)
	}
	rt := e.runner.Runtime
	if o := originOf(rt); o.Profile != f.Origin.Profile || o.Demo != f.Origin.Demo {
		return errors.New("snapshot is for other game data")
	}
	m := rt.Model
	m.Settings, m.Scores, m.CRTAvailable = f.Origin.Settings, f.Origin.Scores, f.CRT
	m.TurnAvailable = f.Turn
	// Replayed games already saved their scores and settings once.
	store, config := m.Store, m.SettingsStore
	m.Store, m.SettingsStore = nil, nil
	runner := source.New(rt, func() time.Time { return e.now })
	journal := &source.Journal{}
	modplayer.Silence(true)
	err := journal.Replay(f.Journal, runner.Apply)
	modplayer.Silence(false)
	m.Store, m.SettingsStore = store, config
	rt.PCM = nil
	if err != nil {
		return err
	}
	if runner.Ticks != f.RunnerTicks || !inProgress(m) || !bytes.Equal(stateHash(m), f.Hash) {
		return errors.New("replay did not reach the suspended game")
	}
	e.adopt(rt, journal, runner.Ticks)
	e.snapshots.origin = f.Origin
	return nil
}

// adopt makes rt, already advanced by ticks recorded in journal, the engine's
// runtime from the current host time on.
func (e *Engine) adopt(rt *frontend.Runtime, journal *source.Journal, ticks uint64) {
	rt.ReuseFrames = true
	r := source.New(rt, func() time.Time { return e.now })
	r.Journal, r.Ticks = journal, ticks
	e.runner = r
	e.musicPicks = rt.Model.MusicPicks
	e.viewPicks = rt.Model.ViewPicks
	e.headPicks = rt.Model.HeadphonesPicks
}

// saveSnapshot writes the suspended game, or removes a stale snapshot when
// no game is in progress.
func (e *Engine) saveSnapshot() {
	s := e.snapshots
	if s == nil {
		return
	}
	m, j := e.runner.Runtime.Model, e.runner.Journal
	if !inProgress(m) || e.runner.Done || j.Ticks > maxSnapshotTicks {
		s.remove()
		return
	}
	var b bytes.Buffer
	f := snapshotFile{Version: snapshotVersion, Origin: s.origin, CRT: m.CRTAvailable, Turn: m.TurnAvailable, RunnerTicks: e.runner.Ticks, Hash: stateHash(m), Journal: j.Bytes()}
	if err := gob.NewEncoder(&b).Encode(&f); err != nil {
		fmt.Fprintln(os.Stderr, "could not encode suspended game:", err)
		return
	}
	tmp := s.path() + ".tmp"
	err := os.WriteFile(tmp, b.Bytes(), 0o600)
	if err == nil {
		err = os.Rename(tmp, s.path())
	}
	if err != nil {
		os.Remove(tmp)
		fmt.Fprintln(os.Stderr, "could not save suspended game:", err)
	}
}
