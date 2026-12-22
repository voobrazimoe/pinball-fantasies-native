package frontend

import (
	"image"
	"image/color"
	"pinballfantasies/internal/assets"
)

// PUTCHAR/fontlist: original 32-pixel-wide source cells, 18-pixel advance,
// second alphabet row at y=13. Unsupported spaces leave the backdrop intact.
func (v *View) selectorTextFont(dst *image.RGBA, f *assets.FrontendPicture, s string, x, y, level int) {
	v.selectorTextFontFade(dst, f, s, x, y, level, 20)
}

func (v *View) selectorTextFontFade(dst *image.RGBA, f *assets.FrontendPicture, s string, x, y, level, denominator int) {
	for _, c := range s {
		sx, sy := -1, 0
		switch {
		case c >= '0' && c <= '9':
			sx = int(c-'0') * 32
		case c >= 'A' && c <= 'J':
			sx = (10 + int(c-'A')) * 32
		case c >= 'K' && c <= 'Z':
			sx = int(c-'K') * 32
			sy = 14
		case c == '-':
			sx = 576
			sy = 14
		case c == '.':
			sx = 512
			sy = 14
		case c == '>':
			sx = 608
			sy = 14
		case c == ':':
			sx = 544
			sy = 14
		}
		if sx >= 0 {
			for yy := 0; yy < 14; yy++ {
				for xx := 0; xx < 24; xx++ {
					px := sx + xx
					py := sy + yy
					if px >= f.Width || py >= f.Height {
						continue
					}
					idx := f.Indices[py*f.Width+px]
					if idx != 0 {
						p := int(idx) * 3
						// SHOWTEXT/JULIUS installs the Party preview DAC bank;
						// the font's own CMAP is not the displayed palette.
						pal := v.Art.Tables[0].Palette
						c := color.RGBA{pal[p], pal[p+1], pal[p+2], 255}
						if f == v.Art.MonoFont {
							c = monoColorScale(idx, level, denominator)
						}
						dst.SetRGBA(x+xx, y+yy, c)
					}
				}
			}
		}
		x += 18
	}
}

// INTRO fade3/fade3b change DAC entries 1,12,14 only.
func monoColor(index byte, step int) color.RGBA { return monoColorScale(index, step, 20) }

func monoColorScale(index byte, step, denominator int) color.RGBA {
	var rgb [3]int
	switch index {
	case 1:
		rgb = [3]int{52, 52, 62}
	case 12:
		rgb = [3]int{37, 37, 45}
	case 14:
		rgb = [3]int{17, 17, 25}
	}
	return color.RGBA{assets.DACRGB(byte(rgb[0] * step / denominator)), assets.DACRGB(byte(rgb[1] * step / denominator)), assets.DACRGB(byte(rgb[2] * step / denominator)), 255}
}

func (v *View) optionsText(out *image.RGBA, font *assets.FrontendPicture, s string, x, y, level int, fading bool) {
	if fading {
		v.selectorTextFontFade(out, font, s, x, y, level, 40)
		return
	}
	v.selectorTextFont(out, font, s, x, y, level)
}
