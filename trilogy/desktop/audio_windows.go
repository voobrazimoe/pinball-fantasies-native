//go:build windows

package desktop

import (
	"fmt"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/diagnostics"
	"os"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var winmm = syscall.NewLazyDLL("winmm.dll")

//go:uintptrescapes
func mm(name string, args ...uintptr) error {
	code, _, _ := cachedProc(winmm, name).Call(args...)
	if code != 0 {
		return fmt.Errorf("waveOut %s: multimedia error %d", name, code)
	}
	return nil
}

const (
	waveBlock  = rate / 250 // frames, 4 ms
	waveBlocks = 128        // bound of outstanding headers
)

type waveFormat struct {
	Tag, Channels      uint16
	Rate, Average      uint32
	Align, Bits, Extra uint16
}
type waveHeader struct {
	Data             uintptr
	Length, Recorded uint32
	User             uintptr
	Flags, Loops     uint32
	Next, Reserved   uintptr
}
type AudioDevice struct {
	id                                            uintptr
	blocks                                        []uintptr // headers and PCM in native LocalAlloc memory; never retained Go pointers
	Dropped, EmptyQueues, LifecycleClears, Starts uint64
	ResetCalls                                    uint64
	started                                       bool
	level                                         audioLevel
	lost                                          bool      // the output failed; the game plays on without it
	retry                                         time.Time // when to try opening it again
}

func header(p uintptr) *waveHeader { return (*waveHeader)(unsafe.Pointer(p)) }
func OpenAudio() (*AudioDevice, error) {
	a := &AudioDevice{}
	if e := a.open(); e != nil {
		return nil, e
	}
	diagnostics.Println("waveOut opened: 48000 Hz stereo signed 16-bit")
	return a, nil
}
func (a *AudioDevice) open() error {
	format := waveFormat{Tag: 1, Channels: 2, Rate: rate, Average: rate * bytesPerFrame, Align: bytesPerFrame, Bits: 16}
	if e := mm("waveOutOpen", uintptr(unsafe.Pointer(&a.id)), 0xffffffff, uintptr(unsafe.Pointer(&format)), 0, 0, 0); e != nil {
		return e
	}
	if e := mm("waveOutPause", a.id); e != nil {
		mm("waveOutClose", a.id)
		return e
	}
	return nil
}

// audioRetry is how often a lost output is tried again.
const audioRetry = 2 * time.Second

// lose gives up an output that failed, such as unplugged headphones with no
// other device. The game goes on silent and reopens the output later.
func (a *AudioDevice) lose(cause error) {
	fmt.Fprintln(os.Stderr, "Audio output lost, trying again:", cause)
	mm("waveOutReset", a.id)
	a.reap(true)
	// Blocks the driver did not give back stay allocated: it may still read them.
	a.blocks = nil
	mm("waveOutClose", a.id)
	a.id, a.started, a.lost = 0, false, true
	a.retry = time.Now().Add(audioRetry)
	a.level.restart()
}

// recovered reports a usable output, reopening a lost one when it is time.
func (a *AudioDevice) recovered() bool {
	if !a.lost {
		return true
	}
	if now := time.Now(); now.Before(a.retry) {
		return false
	} else {
		a.retry = now.Add(audioRetry)
	}
	if a.open() != nil {
		return false
	}
	a.lost = false
	fmt.Fprintln(os.Stderr, "Audio output is back")
	return true
}
func (a *AudioDevice) reap(force bool) (int, error) {
	queued := 0
	keep := a.blocks[:0]
	var failure error
	for _, p := range a.blocks {
		h := header(p)
		if force || atomic.LoadUint32(&h.Flags)&1 != 0 {
			if e := mm("waveOutUnprepareHeader", a.id, p, unsafe.Sizeof(waveHeader{})); e != nil {
				failure = e
				keep = append(keep, p)
			} else {
				cachedProc(kernel32, "LocalFree").Call(p)
			}
		} else {
			queued += int(h.Length)
			keep = append(keep, p)
		}
	}
	a.blocks = keep
	return queued, failure
}
func (a *AudioDevice) reset() error {
	if e := mm("waveOutPause", a.id); e != nil {
		return e
	}
	if e := mm("waveOutReset", a.id); e != nil {
		return e
	}
	a.ResetCalls++
	// Reset may resume device consumption; pause again before accumulating pre-roll.
	if e := mm("waveOutPause", a.id); e != nil {
		return e
	}
	if _, e := a.reap(true); e != nil {
		return e
	}
	if len(a.blocks) != 0 {
		return fmt.Errorf("waveOut reset retained %d buffers", len(a.blocks))
	}
	a.started = false
	a.level.restart()
	return nil
}

// write hands one block to the device.
func (a *AudioDevice) write(pcm []byte) error {
	size := unsafe.Sizeof(waveHeader{})
	p, _, e := cachedProc(kernel32, "LocalAlloc").Call(0x40, size+uintptr(len(pcm)))
	if p == 0 {
		return apiError("audio LocalAlloc", e)
	}
	h := header(p)
	h.Data = p + size
	h.Length = uint32(len(pcm))
	copy(unsafe.Slice((*byte)(unsafe.Pointer(h.Data)), len(pcm)), pcm)
	if e := mm("waveOutPrepareHeader", a.id, p, size); e != nil {
		cachedProc(kernel32, "LocalFree").Call(p)
		return e
	}
	if e := mm("waveOutWrite", a.id, p, size); e != nil {
		if ue := mm("waveOutUnprepareHeader", a.id, p, size); ue != nil {
			a.blocks = append(a.blocks, p)
			return fmt.Errorf("%v; %w", e, ue)
		}
		cachedProc(kernel32, "LocalFree").Call(p)
		return e
	}
	a.blocks = append(a.blocks, p)
	return nil
}

// Queue plays pcm. A failing output is lost and retried, never an error: only
// a caller's mistake is.
func (a *AudioDevice) Queue(pcm []byte) error {
	if len(pcm) == 0 {
		return nil
	}
	if len(pcm)%bytesPerFrame != 0 {
		return fmt.Errorf("waveOut PCM is not stereo frame aligned")
	}
	if len(pcm) > rate*bytesPerFrame/4 {
		return fmt.Errorf("waveOut PCM batch exceeds queue bound")
	}
	if !a.recovered() {
		return nil
	}
	if e := a.queue(pcm); e != nil {
		a.lose(e)
	}
	return nil
}
func (a *AudioDevice) queue(pcm []byte) error {
	queued, e := a.reap(false)
	if e != nil {
		return e
	}
	if a.started && queued == 0 {
		a.EmptyQueues++
		if h := activeWindow; h != nil && os.Getenv("PF12_TRANSITION_LOG") != "" {
			if err := writeTransition(struct {
				Kind         string
				Sequence     uint64
				AtUTC        time.Time
				Drawing      bool
				LastDrawCall string
				Empty        uint64
			}{"queue-empty", h.transitionSequence, time.Now().UTC(), h.drawing, h.lastDrawCall, a.EmptyQueues}); err != nil {
				return err
			}
		}
	}
	// Bound bytes and header count. Slow hosts lose output only, never simulation ticks.
	if queued+len(pcm) > rate*bytesPerFrame/4 || len(a.blocks) >= waveBlocks {
		if e := a.reset(); e != nil {
			return e
		}
		queued = 0
		a.Dropped++
	}
	if a.started {
		pcm = a.level.fit(pcm, queued/bytesPerFrame, time.Now())
	}
	// Short blocks: a block counts as queued until all of it has played.
	for rest := pcm; len(rest) > 0; {
		n := min(len(rest), waveBlock*bytesPerFrame)
		if e := a.write(rest[:n]); e != nil {
			return e
		}
		rest = rest[n:]
	}
	if !a.started && queued+len(pcm) >= audioPreroll*bytesPerFrame {
		if e := mm("waveOutRestart", a.id); e != nil {
			return e
		}
		a.started = true
		a.Starts++
	}
	return nil
}
func (a *AudioDevice) Suspend(paused bool) {
	a.LifecycleClears++
	if a.lost {
		return
	}
	if e := a.reset(); e != nil {
		a.lose(e)
	}
}
func (a *AudioDevice) Close() {
	if a.lost {
		return
	}
	if e := a.reset(); e != nil {
		fmt.Fprintln(os.Stderr, e)
	}
	if e := mm("waveOutClose", a.id); e != nil {
		fmt.Fprintln(os.Stderr, e)
	}
	diagnostics.Printf("waveOut output: queue resets=%d empty-queue observations=%d lifecycle clears=%d starts=%d\n", a.Dropped, a.EmptyQueues, a.LifecycleClears, a.Starts)
}

func (a *AudioDevice) QueuedBytes() int {
	n := 0
	for _, p := range a.blocks {
		h := header(p)
		if atomic.LoadUint32(&h.Flags)&1 == 0 {
			n += int(h.Length)
		}
	}
	return n
}
