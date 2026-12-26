//go:build linux || windows

package desktop

import (
	"image"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
)

// turned is the size that a picture takes once it is turned.
func turned(size image.Point, turn hostabi.Turn) image.Point {
	if turn != hostabi.TurnNone {
		size.X, size.Y = size.Y, size.X
	}
	return size
}

// lineExtent is how many output rows or columns the source's lines share.
func lineExtent(dst image.Rectangle, turn hostabi.Turn) int {
	return turned(dst.Size(), turn).Y
}

// quads are viewport strips by turn: position xy, texture uv with row 0 at
// the picture's top.
var quads = [...][16]float32{
	hostabi.TurnNone: {
		-1, -1, 0, 1,
		1, -1, 1, 1,
		-1, 1, 0, 0,
		1, 1, 1, 0,
	},
	hostabi.TurnRight: {
		-1, -1, 1, 1,
		1, -1, 1, 0,
		-1, 1, 0, 1,
		1, 1, 0, 0,
	},
	hostabi.TurnLeft: {
		-1, -1, 0, 0,
		1, -1, 0, 1,
		-1, 1, 1, 0,
		1, 1, 1, 1,
	},
}

// setTurn takes effect with the next frame.
func (h *hostWindow) setTurn(turn hostabi.Turn) {
	if h.turn != turn {
		h.turn = turn
		h.size = image.Point{} // presentFrame sets up the new shape
	}
}
