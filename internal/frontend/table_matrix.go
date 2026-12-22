package frontend

import (
	"image"
	"pinballfantasies/internal/assets"
	"pinballfantasies/internal/presentation"
)

// tableMatrix is one table's matrix display with the DAC entries it uses for
// a lit and an unlit dot.
type tableMatrix struct {
	table   int
	display *presentation.Display
	on, off byte
}

func (v *View) tableMatrix(table int) tableMatrix {
	switch {
	case table == 2 && v.SpeedMatrix != nil:
		return tableMatrix{table, v.SpeedMatrix, 128, 98}
	case table == 3 && v.GameshowMatrix != nil:
		return tableMatrix{table, v.GameshowMatrix, 153, 114}
	case table == 4 && v.StonesMatrix != nil:
		return tableMatrix{table, v.StonesMatrix, 79, 231}
	}
	return tableMatrix{table, v.Matrix, 242, 96}
}

// drawAt draws dots, which need not be the table's own display, in the
// table's matrix colors.
func (t tableMatrix) drawAt(dst *image.RGBA, dots *presentation.Display, y int) {
	var p [768]byte
	// Table palettes use 20-DAC gray for their unlit lattice.
	gray := int(t.off) * 3
	p[gray], p[gray+1], p[gray+2] = assets.DACRGB(20), assets.DACRGB(20), assets.DACRGB(20)
	p = presentation.MatrixPaletteMode(p, 0, t.on)
	if t.table == 4 {
		p = t.display.SourceMatrixPalette(p)
	}
	dots.DrawAt(dst, p, t.off, t.on, y)
}

func (v *View) matrixText(dst *image.RGBA, s string, x, y, table, matrixY int) {
	t := v.tableMatrix(table)
	d := *t.display
	d.Clear()
	d.On = true
	d.Text(s, x/2, y/2, 13)
	t.display = &d
	t.drawAt(dst, &d, matrixY)
}
