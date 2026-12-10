// Package overlay draws short notices over a game's frame, such as the CRT
// profile picked with S, in a small built-in 5x7 font. A game's core keeps
// a Notice and hands the host the frame with it drawn over.
package overlay

import (
	"image"
	"strings"
)

// glyphs: 7 rows of 5 bits each, '#' set.
var glyphs = map[rune][7]string{
	'A': {" ### ", "#   #", "#   #", "#####", "#   #", "#   #", "#   #"},
	'B': {"#### ", "#   #", "#   #", "#### ", "#   #", "#   #", "#### "},
	'C': {" ####", "#    ", "#    ", "#    ", "#    ", "#    ", " ####"},
	'D': {"#### ", "#   #", "#   #", "#   #", "#   #", "#   #", "#### "},
	'E': {"#####", "#    ", "#    ", "#### ", "#    ", "#    ", "#####"},
	'F': {"#####", "#    ", "#    ", "#### ", "#    ", "#    ", "#    "},
	'G': {" ####", "#    ", "#    ", "#  ##", "#   #", "#   #", " ####"},
	'H': {"#   #", "#   #", "#   #", "#####", "#   #", "#   #", "#   #"},
	'I': {" ### ", "  #  ", "  #  ", "  #  ", "  #  ", "  #  ", " ### "},
	'J': {"  ###", "   # ", "   # ", "   # ", "   # ", "#  # ", " ##  "},
	'K': {"#   #", "#  # ", "# #  ", "##   ", "# #  ", "#  # ", "#   #"},
	'L': {"#    ", "#    ", "#    ", "#    ", "#    ", "#    ", "#####"},
	'M': {"#   #", "## ##", "# # #", "# # #", "#   #", "#   #", "#   #"},
	'N': {"#   #", "##  #", "# # #", "#  ##", "#   #", "#   #", "#   #"},
	'O': {" ### ", "#   #", "#   #", "#   #", "#   #", "#   #", " ### "},
	'P': {"#### ", "#   #", "#   #", "#### ", "#    ", "#    ", "#    "},
	'Q': {" ### ", "#   #", "#   #", "#   #", "# # #", "#  # ", " ## #"},
	'R': {"#### ", "#   #", "#   #", "#### ", "# #  ", "#  # ", "#   #"},
	'S': {" ####", "#    ", "#    ", " ### ", "    #", "    #", "#### "},
	'T': {"#####", "  #  ", "  #  ", "  #  ", "  #  ", "  #  ", "  #  "},
	'U': {"#   #", "#   #", "#   #", "#   #", "#   #", "#   #", " ### "},
	'V': {"#   #", "#   #", "#   #", "#   #", "#   #", " # # ", "  #  "},
	'W': {"#   #", "#   #", "#   #", "# # #", "# # #", "# # #", " # # "},
	'X': {"#   #", "#   #", " # # ", "  #  ", " # # ", "#   #", "#   #"},
	'Y': {"#   #", "#   #", " # # ", "  #  ", "  #  ", "  #  ", "  #  "},
	'Z': {"#####", "    #", "   # ", "  #  ", " #   ", "#    ", "#####"},
	'0': {" ### ", "#   #", "#  ##", "# # #", "##  #", "#   #", " ### "},
	'1': {"  #  ", " ##  ", "  #  ", "  #  ", "  #  ", "  #  ", " ### "},
	'2': {" ### ", "#   #", "    #", "   # ", "  #  ", " #   ", "#####"},
	'3': {"#### ", "    #", "    #", " ### ", "    #", "    #", "#### "},
	'4': {"   # ", "  ## ", " # # ", "#  # ", "#####", "   # ", "   # "},
	'5': {"#####", "#    ", "#### ", "    #", "    #", "#   #", " ### "},
	'6': {" ### ", "#    ", "#    ", "#### ", "#   #", "#   #", " ### "},
	'7': {"#####", "    #", "   # ", "  #  ", "  #  ", "  #  ", "  #  "},
	'8': {" ### ", "#   #", "#   #", " ### ", "#   #", "#   #", " ### "},
	'9': {" ### ", "#   #", "#   #", " ####", "    #", "    #", " ### "},
	':': {"     ", "  #  ", "  #  ", "     ", "  #  ", "  #  ", "     "},
	'-': {"     ", "     ", "     ", " ### ", "     ", "     ", "     "},
}

// Draw writes text (upper case letters, digits, ':', '-', spaces) in the
// top left corner of img on a dark box, scaled so it reads the same on a
// 320- or 640-pixel frame.
func Draw(img *image.RGBA, text string) {
	text = strings.ToUpper(text)
	scale := max(1, img.Rect.Dx()/320)
	w := (len([]rune(text))*6 + 3) * scale
	h := 11 * scale
	fill := func(x, y, n int, v uint8) {
		for dy := 0; dy < n; dy++ {
			for dx := 0; dx < n; dx++ {
				p := image.Pt(img.Rect.Min.X+x+dx, img.Rect.Min.Y+y+dy)
				if !p.In(img.Rect) {
					continue
				}
				i := img.PixOffset(p.X, p.Y)
				img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = v, v, v, 0xFF
			}
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			fill(x, y, 1, 0)
		}
	}
	for i, r := range []rune(text) {
		g := glyphs[r]
		for row, bits := range g {
			for col, c := range bits {
				if c == '#' {
					fill((2+i*6+col)*scale, (2+row)*scale, scale, 0xFF)
				}
			}
		}
	}
}

// Notice is a text shown until a host clock time (nanoseconds).
type Notice struct {
	Text  string
	until int64
}

// NoticeTime is how long a notice stays: two seconds.
const NoticeTime = int64(2e9)

// Show shows text from now for NoticeTime.
func (n *Notice) Show(text string, now int64) { n.Text, n.until = text, now+NoticeTime }

// Active reports whether the notice shows at now.
func (n *Notice) Active(now int64) bool { return now < n.until }

// Over returns frame with the notice drawn over a copy kept in buf (the
// game's own frame is not touched), or frame itself when nothing shows.
func (n *Notice) Over(buf **image.RGBA, frame *image.RGBA, now int64) *image.RGBA {
	if frame == nil || !n.Active(now) {
		return frame
	}
	b := *buf
	if b == nil || b.Rect != frame.Rect {
		b = image.NewRGBA(frame.Rect)
		*buf = b
	}
	copy(b.Pix, frame.Pix)
	Draw(b, n.Text)
	return b
}
