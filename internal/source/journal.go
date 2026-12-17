package source

import (
	"bytes"
	"encoding/binary"
	"errors"
	"pinballfantasies/internal/frontend"
)

// Journal records every input the runner hands to the runtime, in order, so
// that a new process can replay a suspended game from the same start. Ticks
// with the same input (usually only held flippers) are stored as one run.
type Journal struct {
	runs  []byte // completed runs: count, length, encoded input
	last  []byte // input of the open run
	count uint64 // ticks in the open run
	Ticks uint64 // all recorded inputs
}

const (
	bitLeft = 1 << iota
	bitRight
	bitDown
	bitRelease
	bitTilt
	bitMouseFire
	bitTouchSet
	bitLegacyLeft
	bitLegacyRight
	bitLegacyDown
	bitLegacyRelease
	bitLegacyTilt
	bitClose
	bitFocusLost
)

func encodeInput(in frontend.Input) []byte {
	flags := uint64(0)
	set := func(bit uint64, on bool) {
		if on {
			flags |= bit
		}
	}
	g := in.Gameplay
	set(bitLeft, g.Left)
	set(bitRight, g.Right)
	set(bitDown, g.Down)
	set(bitRelease, g.Release)
	set(bitTilt, g.Tilt)
	set(bitMouseFire, g.MouseFire)
	set(bitTouchSet, g.TouchSet)
	set(bitLegacyLeft, in.Left)
	set(bitLegacyRight, in.Right)
	set(bitLegacyDown, in.Down)
	set(bitLegacyRelease, in.Release)
	set(bitLegacyTilt, in.Tilt)
	set(bitClose, in.Close)
	set(bitFocusLost, in.FocusLost)
	b := binary.AppendUvarint(nil, flags)
	b = binary.AppendVarint(b, int64(g.MouseY))
	b = binary.AppendVarint(b, int64(g.TouchTarget))
	b = binary.AppendUvarint(b, uint64(len(in.Keys)))
	for _, k := range in.Keys {
		b = append(b, byte(k))
	}
	return b
}

func decodeInput(b []byte) (frontend.Input, error) {
	r := bytes.NewReader(b)
	flags, err := binary.ReadUvarint(r)
	if err != nil {
		return frontend.Input{}, err
	}
	mouse, err := binary.ReadVarint(r)
	if err != nil {
		return frontend.Input{}, err
	}
	touch, err := binary.ReadVarint(r)
	if err != nil {
		return frontend.Input{}, err
	}
	n, err := binary.ReadUvarint(r)
	if err != nil || n != uint64(r.Len()) {
		return frontend.Input{}, errors.New("journal: bad input record")
	}
	on := func(bit uint64) bool { return flags&bit != 0 }
	var in frontend.Input
	in.Gameplay.Left, in.Gameplay.Right, in.Gameplay.Down = on(bitLeft), on(bitRight), on(bitDown)
	in.Gameplay.Release, in.Gameplay.Tilt = on(bitRelease), on(bitTilt)
	in.Gameplay.MouseFire, in.Gameplay.TouchSet = on(bitMouseFire), on(bitTouchSet)
	in.Gameplay.MouseY, in.Gameplay.TouchTarget = int(mouse), int(touch)
	in.Left, in.Right, in.Down, in.Release, in.Tilt = on(bitLegacyLeft), on(bitLegacyRight), on(bitLegacyDown), on(bitLegacyRelease), on(bitLegacyTilt)
	in.Close, in.FocusLost = on(bitClose), on(bitFocusLost)
	for i := uint64(0); i < n; i++ {
		k, _ := r.ReadByte()
		in.Keys = append(in.Keys, frontend.Key(k))
	}
	return in, nil
}

// Record appends one input as the runtime received it. A FocusLost input
// stands for Runtime.FocusLost(in.Close).
func (j *Journal) Record(in frontend.Input) {
	b := encodeInput(in)
	j.Ticks++
	if j.count > 0 && bytes.Equal(b, j.last) {
		j.count++
		return
	}
	j.flush()
	j.last, j.count = b, 1
}

func (j *Journal) flush() {
	if j.count == 0 {
		return
	}
	j.runs = binary.AppendUvarint(j.runs, j.count)
	j.runs = binary.AppendUvarint(j.runs, uint64(len(j.last)))
	j.runs = append(j.runs, j.last...)
	j.count = 0
}

// Bytes encodes the whole journal.
func (j *Journal) Bytes() []byte {
	out := append([]byte(nil), j.runs...)
	if j.count > 0 {
		out = binary.AppendUvarint(out, j.count)
		out = binary.AppendUvarint(out, uint64(len(j.last)))
		out = append(out, j.last...)
	}
	return out
}

// Replay decodes an encoded journal, calling f for each recorded input in
// order, and records them again in j so the journal continues from them.
func (j *Journal) Replay(data []byte, f func(frontend.Input) error) error {
	r := bytes.NewReader(data)
	for r.Len() > 0 {
		count, err := binary.ReadUvarint(r)
		if err != nil || count == 0 {
			return errors.New("journal: bad run")
		}
		n, err := binary.ReadUvarint(r)
		if err != nil || n > uint64(r.Len()) {
			return errors.New("journal: bad run length")
		}
		b := make([]byte, n)
		r.Read(b)
		in, err := decodeInput(b)
		if err != nil {
			return err
		}
		for ; count > 0; count-- {
			if err := f(in); err != nil {
				return err
			}
			j.Record(in)
		}
	}
	return nil
}
