//go:build js && wasm

// pfweb is the engine for hosts/web: the game compiled to WebAssembly, with
// its calls on the JavaScript object pinball. Files are ordinary paths in the
// page's own file system (hosts/web/files.js).
package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall/js"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/original"

	"pinballfantasies/port"
)

const maxUnpacked = 1 << 30 // the files of one zip, unpacked

var (
	game   hostabi.Core
	pixels js.Value // Uint8Array shared with the page, as large as the frame
	sound  js.Value // Uint8Array for one block of PCM
	queue  js.Value // the page's function that takes the block
)

func main() {
	api := js.Global().Get("Object").New()
	call := func(name string, f func(args []js.Value) (any, error)) {
		api.Set(name, js.FuncOf(func(_ js.Value, args []js.Value) (result any) {
			// The page gets a panic as an ordinary error, with the engine alive.
			defer func() {
				if p := recover(); p != nil {
					result = failure(fmt.Errorf("internal error: %v", p))
				}
			}()
			v, err := f(args)
			if err != nil {
				return failure(err)
			}
			return v
		}))
	}
	call("ready", func(a []js.Value) (any, error) { return port.Ready(a[0].String()), nil })
	call("demo", func([]js.Value) (any, error) {
		dir, _, err := port.Demo()
		return dir, err
	})
	call("import", func(a []js.Value) (any, error) { return nil, importFiles(a[0].String(), a[1].String()) })
	call("load", func(a []js.Value) (any, error) {
		if err := closeGame(); err != nil {
			return nil, err
		}
		g, err := port.Load(a[0].String(), a[1].String(), nanoseconds(a[2]))
		if err != nil {
			return nil, err
		}
		g.SetCRTSupport(a[4].Bool())
		game, queue = g, a[3]
		return nil, nil
	})
	call("close", func([]js.Value) (any, error) { return nil, closeGame() })

	// The calls below need a loaded game.
	play := func(name string, f func(args []js.Value) (any, error)) {
		call(name, func(a []js.Value) (any, error) {
			if game == nil {
				return nil, errors.New("no game is loaded")
			}
			return f(a)
		})
	}
	play("advance", func(a []js.Value) (any, error) { return nil, game.Advance(nanoseconds(a[0]), sendSound) })
	play("frame", func([]js.Value) (any, error) { return frame(), nil })
	play("state", func([]js.Value) (any, error) {
		// One number, so that asking each frame makes no garbage in the page.
		s := game.State()
		flags := 0
		for i, set := range []bool{s.Suspended, s.Done, s.MouseActive, s.Gamepad} {
			if set {
				flags |= 1 << i
			}
		}
		return float64(s.Tick)*16384 + float64(s.CRT&3)*4096 + float64(s.Table&15)*256 + float64(s.Mode&15)*16 + float64(flags), nil
	})
	play("suspend", func([]js.Value) (any, error) { return nil, game.Suspend() })
	play("resume", func(a []js.Value) (any, error) { return nil, game.Resume(nanoseconds(a[0])) })
	play("action", func(a []js.Value) (any, error) {
		return nil, game.SetAction(uint32(a[0].Int()), a[1].Bool())
	})
	play("gamepad", func(a []js.Value) (any, error) {
		return nil, game.Gamepad(a[0].Int(), a[1].Int(), a[2].Int())
	})
	play("key", func(a []js.Value) (any, error) { game.Key(uint8(a[0].Int())); return nil, nil })
	play("release", func([]js.Value) (any, error) { game.Release(); return nil, nil })
	play("plungerTarget", func(a []js.Value) (any, error) { game.PlungerTarget(int32(a[0].Int())); return nil, nil })
	play("plungerFire", func([]js.Value) (any, error) { game.PlungerFire(); return nil, nil })
	play("fullTable", func(a []js.Value) (any, error) { game.SetPresentation(a[0].Bool()); return nil, nil })

	js.Global().Set("pinball", api)
	js.Global().Call("pinballLoaded")
	select {}
}

func failure(err error) js.Value { return js.Global().Get("Error").New(err.Error()) }

// nanoseconds turns the page's performance.now() into the host clock.
func nanoseconds(ms js.Value) int64 { return int64(ms.Float() * 1e6) }

func closeGame() error {
	if game == nil {
		return nil
	}
	g := game
	game = nil
	return g.Close()
}

func sendSound(pcm []byte) error {
	if sound.IsUndefined() || sound.Length() != len(pcm) {
		sound = js.Global().Get("Uint8Array").New(len(pcm))
	}
	js.CopyBytesToJS(sound, pcm)
	queue.Invoke(sound)
	return nil
}

// frame copies the picture to the shared array and returns width*65536+height.
func frame() int {
	picture := game.Frame()
	w, h := picture.Rect.Dx(), picture.Rect.Dy()
	size := w * h * 4
	if pixels.IsUndefined() || pixels.Length() != size {
		pixels = js.Global().Get("Uint8Array").New(size)
		js.Global().Get("pinball").Set("pixels", pixels)
	}
	if picture.Stride == w*4 {
		js.CopyBytesToJS(pixels, picture.Pix[:size])
	} else {
		for y := range h {
			js.CopyBytesToJS(pixels.Call("subarray", y*w*4, (y+1)*w*4), picture.Pix[y*picture.Stride:][:w*4])
		}
	}
	return w<<16 | h
}

// importFiles finds the full game in what the player chose, now in the folder
// chosen, and copies it to data, which must not exist yet.
func importFiles(chosen, data string) error {
	entries, err := os.ReadDir(chosen)
	if err != nil {
		return err
	}
	for i, e := range entries {
		if !strings.EqualFold(filepath.Ext(e.Name()), ".zip") {
			continue
		}
		name := filepath.Join(chosen, e.Name())
		if err := unzip(name, filepath.Join(chosen, fmt.Sprintf("zip%d", i))); err != nil {
			return fmt.Errorf("%s: %w", e.Name(), err)
		}
		if err := os.Remove(name); err != nil {
			return err
		}
	}
	dir, cleanup, err := original.Find(chosen, os.TempDir(), func(dir string) bool { return port.Found([]string{dir}) != "" })
	defer cleanup()
	if err != nil {
		return err
	}
	stage := data + ".staging"
	if err := os.RemoveAll(stage); err != nil {
		return err
	}
	if err := os.MkdirAll(stage, 0o700); err != nil {
		return err
	}
	err = port.Copy([]string{dir}, stage)
	if err == nil {
		err = port.Check(stage)
	}
	if err == nil {
		err = os.Rename(stage, data)
	}
	if err != nil {
		os.RemoveAll(stage)
	}
	return err
}

func unzip(name, dir string) error {
	z, err := zip.OpenReader(name)
	if err != nil {
		return err
	}
	defer z.Close()
	left := int64(maxUnpacked)
	for _, f := range z.File {
		path := filepath.FromSlash(strings.ReplaceAll(f.Name, `\`, "/"))
		if f.FileInfo().IsDir() || !filepath.IsLocal(path) {
			continue
		}
		target := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}
		n, err := unzipFile(f, target, left)
		if err != nil {
			return err
		}
		if left -= n; left <= 0 {
			return errors.New("the zip is too large")
		}
	}
	return nil
}

func unzipFile(f *zip.File, target string, limit int64) (int64, error) {
	r, err := f.Open()
	if err != nil {
		return 0, err
	}
	defer r.Close()
	w, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(w, io.LimitReader(r, limit))
	return n, errors.Join(err, w.Close())
}
