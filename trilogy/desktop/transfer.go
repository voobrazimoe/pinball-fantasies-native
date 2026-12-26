//go:build linux || windows

package desktop

import (
	"image"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
)

// aspectRect works in actual client pixels; logical coordinates never see DPI.
func aspectRect(client, logical image.Point) image.Rectangle {
	if client.X <= 0 || client.Y <= 0 || logical.X <= 0 || logical.Y <= 0 {
		return image.Rectangle{}
	}
	w, h := client.X, client.X*logical.Y/logical.X
	if h > client.Y {
		h = client.Y
		w = client.Y * logical.X / logical.Y
	}
	x, y := (client.X-w)/2, (client.Y-h)/2
	return image.Rect(x, y, x+w, y+h)
}

// frameBGRA transfers RGBA to packed top-down BGRX, including nonzero origins/stride.
// A turned frame comes out turned(f.Rect.Size(), turn) in size.
func frameBGRA(dst []byte, f *image.RGBA, turn hostabi.Turn) []byte {
	n := f.Rect.Dx() * f.Rect.Dy() * 4
	if cap(dst) < n {
		dst = make([]byte, n)
	} else {
		dst = dst[:n]
	}
	w, h := f.Rect.Dx(), f.Rect.Dy()
	// Where the first pixel goes, and how far the next column and row are.
	first, column, row := 0, 1, w
	switch turn {
	case hostabi.TurnRight:
		first, column, row = h-1, h, -1
	case hostabi.TurnLeft:
		first, column, row = (w-1)*h, -h, 1
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			src := f.PixOffset(f.Rect.Min.X+x, f.Rect.Min.Y+y)
			i := (first + x*column + y*row) * 4
			dst[i], dst[i+1], dst[i+2], dst[i+3] = f.Pix[src+2], f.Pix[src+1], f.Pix[src], 0
		}
	}
	return dst
}
