//go:build windows

package desktop

import (
	"image"
	"runtime"
	"testing"
	"time"
)

// A failing output, such as unplugged headphones, must not end the game.
func TestLostAudioOutputKeepsPlaying(t *testing.T) {
	a := &AudioDevice{id: 0xdead} // no such device: every call fails
	pcm := make([]byte, 480*bytesPerFrame)
	if e := a.Queue(pcm); e != nil || !a.lost {
		t.Fatalf("lost=%t error=%v", a.lost, e)
	}
	a.Suspend(true)
	a.Suspend(false)
	a.retry = time.Time{} // time to try again, with or without a real device
	if e := a.Queue(pcm); e != nil {
		t.Fatal(e)
	}
	t.Logf("reopened=%t", !a.lost)
	a.Close()
}

func TestLostOpenGLDrawsWithGDI(t *testing.T) {
	runtime.LockOSThread() // the window and its OpenGL context belong to one thread
	defer runtime.UnlockOSThread()
	frame := image.NewRGBA(image.Rect(0, 0, 320, 240))
	h, e := openHost(frame)
	if e != nil {
		t.Skip("no window here:", e)
	}
	defer h.Close()
	if h.gl == nil {
		t.Skip("no OpenGL 2 here")
	}
	if e := h.Present(frame); e != nil || h.gl == nil {
		t.Fatalf("OpenGL present: %v", e)
	}
	h.gl.dc = 0xdead // SwapBuffers fails from now on
	if e := h.Present(frame); e != nil {
		t.Fatal(e)
	}
	if h.gl != nil || h.blits == 0 || h.presentCRT(crtOff) {
		t.Fatalf("still OpenGL=%t blits=%d", h.gl != nil, h.blits)
	}
	if e := h.Present(frame); e != nil {
		t.Fatal(e)
	}
}
