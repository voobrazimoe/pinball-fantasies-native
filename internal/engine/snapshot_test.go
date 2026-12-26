package engine

import (
	"bytes"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"

	"pinballfantasies/internal/demodata"
	"pinballfantasies/internal/frontend"
)

// snapshotScript drives an engine through INTRO into a played table with
// flippers, launches and drains. Step numbers keep two engines in step.
func snapshotScript(t *testing.T, e *Engine, step int, table, players frontend.Key) {
	t.Helper()
	switch frontend.Mode(e.State().Mode) {
	case frontend.Startup, frontend.Selector, frontend.SelectorText:
		if step%200 == 199 {
			if step%400 == 399 {
				e.Key(uint8(table))
			} else {
				e.Key(uint8(frontend.Space))
			}
		}
	case frontend.TableAttract:
		if step%100 == 99 {
			e.Key(uint8(players))
		}
	case frontend.Playing:
		mustAction(t, e, Left, step%93 < 18)
		mustAction(t, e, Right, step%71 < 14)
		mustAction(t, e, Spring, step%300 < 40)
		if step%2500 == 1234 {
			e.Key(uint8(frontend.M))
		}
		if step%1700 == 901 { // by the program around the game, or in its options
			e.SetTurn(hostabi.Turn(e.runner.Runtime.Model.Settings.Turn).Next())
		}
	case frontend.Paused:
		if step%20 == 19 {
			e.Key(uint8(frontend.Enter))
		}
	default:
		if step%50 == 49 {
			e.Key(uint8(frontend.Enter))
		}
	}
}

func advanceTick(t *testing.T, e *Engine) {
	t.Helper()
	if err := e.Advance(e.runner.Next.UnixNano(), nil); err != nil {
		t.Fatal(err)
	}
}

func frameSum(e *Engine) uint32 {
	f := e.Frame()
	return crc32.ChecksumIEEE(f.Pix)
}

// A game suspended mid-play and restored by a new process continues exactly
// as the original would: same state, same frames, same sound.
func testSnapshotRestore(t *testing.T, data string, table, players frontend.Key, suspendAt []int) {
	state := t.TempDir()
	a, err := Load(data, state, 0)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := filepath.Join(state, SnapshotName)
	step := 0
	for _, at := range suspendAt {
		for ; step < at; step++ {
			snapshotScript(t, a, step, table, players)
			advanceTick(t, a)
			if step%3 == 0 {
				frameSum(a) // drawing must not change the game
			}
		}
		if err := a.Suspend(); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(snapshot); err != nil {
			t.Fatalf("step %d mode %v: no snapshot: %v", step, frontend.Mode(a.State().Mode), err)
		}
		if step != suspendAt[len(suspendAt)-1] {
			// An ordinary return to the app removes it again.
			a.now = a.now.Add(1e9)
			if err := a.Resume(a.now.UnixNano()); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(snapshot); !os.IsNotExist(err) {
				t.Fatal("snapshot kept after resume")
			}
		}
	}
	want := stateHash(a.runner.Runtime.Model)

	b, err := Load(data, state, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(snapshot); !os.IsNotExist(err) {
		t.Fatal("snapshot not consumed by the restore")
	}
	if !bytes.Equal(stateHash(b.runner.Runtime.Model), want) {
		t.Fatal("restored state differs")
	}
	if m := frontend.Mode(b.State().Mode); m != frontend.Paused {
		t.Fatalf("restored mode %v, want paused", m)
	}
	if b.State().Tick != a.State().Tick {
		t.Fatal("restored tick", b.State().Tick, a.State().Tick)
	}
	// Both play on with the same input. The restored engine starts paused,
	// not suspended, as a new process does.
	a.now = a.now.Add(1e9)
	if err := a.Resume(a.now.UnixNano()); err != nil {
		t.Fatal(err)
	}
	var pa, pb bytes.Buffer
	restored := step
	for end := step + 6000; step < end; step++ {
		snapshotScript(t, a, step, table, players)
		snapshotScript(t, b, step, table, players)
		if err := a.Advance(a.runner.Next.UnixNano(), func(p []byte) error { pa.Write(p); return nil }); err != nil {
			t.Fatal(err)
		}
		if err := b.Advance(b.runner.Next.UnixNano(), func(p []byte) error { pb.Write(p); return nil }); err != nil {
			t.Fatal(err)
		}
		// Flipper art is drawn as deltas from the last drawn frame, so a
		// table that was never drawn can differ there until the flippers
		// have moved; the game itself must match from the first tick.
		if step%7 == 0 && frameSum(a) != frameSum(b) {
			if step-restored > 300 {
				t.Fatalf("step %d: frames differ after restore", step)
			}
			if !bytes.Equal(stateHash(a.runner.Runtime.Model), stateHash(b.runner.Runtime.Model)) {
				t.Fatalf("step %d: state differs after restore", step)
			}
		}
	}
	if !bytes.Equal(pa.Bytes(), pb.Bytes()) {
		t.Fatal("sound differs after restore")
	}
	if !bytes.Equal(stateHash(a.runner.Runtime.Model), stateHash(b.runner.Runtime.Model)) {
		t.Fatal("state differs after playing on")
	}
	// The restored engine journals the replayed input too: a second
	// suspend and restore still works.
	if err := b.Suspend(); err != nil {
		t.Fatal(err)
	}
	if !inProgress(b.runner.Runtime.Model) {
		t.Skip("game ended before the second suspend")
	}
	c, err := Load(data, state, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stateHash(c.runner.Runtime.Model), stateHash(b.runner.Runtime.Model)) {
		t.Fatal("second restore differs")
	}
}

func bundledDemo(t *testing.T) string {
	dir, cleanup, err := demodata.Extract()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	return dir
}

func TestSnapshotRestoresDemoGame(t *testing.T) {
	testSnapshotRestore(t, bundledDemo(t), frontend.F1, frontend.F1, []int{2500, 4100, 7000})
}

// With PF_SNAPSHOT_DATA naming a full DOS installation, every table is
// restored, with several players.
func TestSnapshotRestoresFullGame(t *testing.T) {
	data := os.Getenv("PF_SNAPSHOT_DATA")
	if data == "" {
		t.Skip("PF_SNAPSHOT_DATA not set")
	}
	for i, table := range []frontend.Key{frontend.F1, frontend.F2, frontend.F3, frontend.F4} {
		t.Run(fmt.Sprint("table", i+1), func(t *testing.T) {
			testSnapshotRestore(t, data, table, frontend.F3, []int{3000, 9000, 15000})
		})
	}
}

func TestSnapshotOnlyDuringAGame(t *testing.T) {
	data, state := bundledDemo(t), t.TempDir()
	e, err := Load(data, state, 0)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := filepath.Join(state, SnapshotName)
	for step := 0; step < 150; step++ {
		advanceTick(t, e)
	}
	if err := e.Suspend(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(snapshot); !os.IsNotExist(err) {
		t.Fatal("snapshot written outside a game")
	}
	if err := os.WriteFile(snapshot, []byte("damaged"), 0o600); err != nil {
		t.Fatal(err)
	}
	e, err = Load(data, state, 0)
	if err != nil {
		t.Fatal("damaged snapshot stopped the launch:", err)
	}
	if m := frontend.Mode(e.State().Mode); m != frontend.Startup || e.State().Tick != 0 {
		t.Fatal("damaged snapshot changed the launch", m)
	}
	if _, err := os.Stat(snapshot); !os.IsNotExist(err) {
		t.Fatal("damaged snapshot kept")
	}
}

// Quitting a running game is not suspending it: Close removes the snapshot,
// unless the app was in the background when it was closed.
func TestSnapshotClose(t *testing.T) {
	data, state := bundledDemo(t), t.TempDir()
	snapshot := filepath.Join(state, SnapshotName)
	play := func() *Engine {
		e, err := Load(data, state, 0)
		if err != nil {
			t.Fatal(err)
		}
		for step := 0; step < 2500; step++ {
			snapshotScript(t, e, step, frontend.F1, frontend.F1)
			advanceTick(t, e)
		}
		if err := e.Suspend(); err != nil {
			t.Fatal(err)
		}
		return e
	}
	e := play()
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(snapshot); err != nil {
		t.Fatal("background close removed the snapshot")
	}
	os.Remove(snapshot)
	e = play()
	e.now = e.now.Add(1e9)
	if err := e.Resume(e.now.UnixNano()); err != nil {
		t.Fatal(err)
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(snapshot); !os.IsNotExist(err) {
		t.Fatal("quitting kept the snapshot")
	}
}

// The demo is unpacked to another folder at each start.
func TestSnapshotFromAnotherFolder(t *testing.T) {
	state := t.TempDir()
	var ticks [2]uint64
	for i := range ticks {
		data, cleanup, err := demodata.Extract()
		if err != nil {
			t.Fatal(err)
		}
		defer cleanup()
		e, err := Load(data, state, 0)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			for step := range 4000 {
				snapshotScript(t, e, step, frontend.F1, frontend.F1)
				advanceTick(t, e)
			}
			if err := e.Suspend(); err != nil {
				t.Fatal(err)
			}
		}
		ticks[i] = e.State().Tick
	}
	if ticks[0] != ticks[1] {
		t.Errorf("restored to tick %d, not %d", ticks[1], ticks[0])
	}
}
