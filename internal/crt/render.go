// Package crt renders the CRT profiles at the host's drawable scale. The game
// frame stays in source coordinates for viewport geometry and hit testing.
package crt

import (
	"image"
	"math"
	"pinballfantasies/internal/settings"
)

const (
	weightUnit = 256
	linearMax  = 4095
	beamLevels = 8
	// Bound work on high-DPI displays. The native presenter scales this raster
	// to its viewport, and the beam is softened at the raster's sampling rate.
	maxPixels = 820000
)

type horizontalTap struct {
	index  [4]int
	weight [4]int
}

type verticalTap struct {
	first, second int
	weightFirst   [beamLevels]int
	weightSecond  [beamLevels]int
}

type linearRGB struct{ r, g, b uint16 }

// Renderer caches sampling coefficients and storage. A host owns one renderer
// and calls it serially while presenting frames.
type Renderer struct {
	mode                settings.CRTMode
	source, destination image.Point
	x                   []horizontalTap
	y                   []verticalTap
	rows                []linearRGB
	result              *image.RGBA
}

func LogicalSize(source image.Point) image.Point {
	if source == image.Pt(640, 240) {
		return image.Pt(640, 480)
	}
	return source
}

func rasterSize(source, drawable image.Point) image.Point {
	logical := LogicalSize(source)
	scale := math.Min(float64(drawable.X)/float64(logical.X), float64(drawable.Y)/float64(logical.Y))
	if area := scale * scale * float64(logical.X) * float64(logical.Y); area > maxPixels {
		scale *= math.Sqrt(maxPixels / area)
	}
	return image.Pt(max(1, int(float64(logical.X)*scale)), max(1, int(float64(logical.Y)*scale)))
}

// Frame returns an opaque presentation raster valid through the next call.
// OFF returns the original frame without resampling or changing its pixels.
func (r *Renderer) Frame(src *image.RGBA, drawable image.Point, mode settings.CRTMode) *image.RGBA {
	if mode == settings.CRTOff || drawable.X <= 0 || drawable.Y <= 0 || src.Rect.Empty() {
		return src
	}
	input := src.Rect.Size()
	output := rasterSize(input, drawable)
	if r.mode != mode || r.source != input || r.destination != output {
		r.configure(input, output, mode)
	}

	for y := 0; y < input.Y; y++ {
		row := src.Pix[y*src.Stride:][:input.X*4]
		r.filterRow(r.rows[y*output.X:][:output.X], row)
	}
	for y, tap := range r.y {
		a := r.rows[tap.first*output.X:][:output.X]
		b := r.rows[tap.second*output.X:][:output.X]
		out := r.result.Pix[y*r.result.Stride:][:output.X*4]
		for x, first := range a {
			second := b[x]
			weightA, weightB := tap.weightFirst[0], tap.weightSecond[0]
			if mode == settings.CRTHyllian {
				weightA = tap.weightFirst[beamIndex(first)]
				weightB = tap.weightSecond[beamIndex(second)]
			}
			i := x * 4
			out[i] = encodeLinear(first.r, second.r, weightA, weightB)
			out[i+1] = encodeLinear(first.g, second.g, weightA, weightB)
			out[i+2] = encodeLinear(first.b, second.b, weightA, weightB)
			out[i+3] = 255
		}
	}
	return r.result
}

func (r *Renderer) configure(input, output image.Point, mode settings.CRTMode) {
	r.source, r.destination, r.mode = input, output, mode
	if r.result == nil || r.result.Rect.Size() != output {
		r.result = image.NewRGBA(image.Rectangle{Max: output})
	}
	if cap(r.rows) < output.X*input.Y {
		r.rows = make([]linearRGB, output.X*input.Y)
	}
	r.rows = r.rows[:output.X*input.Y]
	if cap(r.x) < output.X {
		r.x = make([]horizontalTap, output.X)
	}
	if cap(r.y) < output.Y {
		r.y = make([]verticalTap, output.Y)
	}
	r.x, r.y = r.x[:output.X], r.y[:output.Y]
	for x := range r.x {
		position := (float64(x)+0.5)*float64(input.X)/float64(output.X) - 0.5
		r.x[x] = horizontal(position, input.X, mode)
	}
	// Broaden the effective beam as each line approaches one output pixel.
	// The sinc term averages the periodic modulation over the pixel footprint.
	scale := float64(output.Y) / float64(input.Y)
	strength := smoothStep((scale - 1.05) / 1.25)
	footprint := math.Pi / scale
	strength *= max(0, math.Sin(footprint)/footprint)
	for y := range r.y {
		position := (float64(y)+0.5)*float64(input.Y)/float64(output.Y) - 0.5
		r.y[y] = vertical(position, input.Y, strength, mode)
	}
}

func horizontal(position float64, size int, mode settings.CRTMode) horizontalTap {
	base := int(math.Floor(position))
	fraction := position - float64(base)
	var weights [4]float64
	switch mode {
	case settings.CRTLottesFast:
		var sum float64
		for i := range weights {
			distance := fraction + 1 - float64(i)
			weights[i] = math.Exp2(-3.2 * distance * distance)
			sum += weights[i]
		}
		for i := range weights {
			weights[i] /= sum
		}
	case settings.CRTHyllian:
		for i := range weights {
			distance := math.Abs(fraction + 1 - float64(i))
			if distance < 1 {
				weights[i] = 1 + distance*distance*(1.5*distance-2.5)
			} else {
				weights[i] = 2 + distance*(-4+distance*(2.5-0.5*distance))
			}
		}
	case settings.CRTPiLite:
		mix := smoothStep((fraction - 0.24) / 0.52)
		weights[1], weights[2] = 1-mix, mix
	}
	var tap horizontalTap
	var sum int
	for i, weight := range weights {
		tap.index[i] = min(size-1, max(0, base+i-1)) * 4
		tap.weight[i] = int(math.Round(weight * weightUnit))
		sum += tap.weight[i]
	}
	tap.weight[1] += weightUnit - sum
	return tap
}

func vertical(position float64, size int, strength float64, mode settings.CRTMode) verticalTap {
	base := int(math.Floor(position))
	fraction := position - float64(base)
	tap := verticalTap{first: min(size-1, max(0, base)), second: min(size-1, max(0, base+1))}
	for level := range tap.weightFirst {
		var first, second float64
		switch mode {
		case settings.CRTLottesFast:
			first = raisedCosine(fraction)
			second = raisedCosine(1 - fraction)
		case settings.CRTHyllian:
			width := 0.28 + 0.19*float64(level)/float64(beamLevels-1)
			first = gaussianBeam(fraction, width)
			second = gaussianBeam(1-fraction, width)
		case settings.CRTPiLite:
			energy := 1 + 0.11*math.Cos(2*math.Pi*fraction)
			second = smoothStep(fraction) * energy
			first = energy - second
		}
		tap.weightFirst[level] = int(math.Round(weightUnit * ((1-fraction)*(1-strength) + first*strength)))
		tap.weightSecond[level] = int(math.Round(weightUnit * (fraction*(1-strength) + second*strength)))
	}
	return tap
}

// The two neighboring scanlines follow a windowed cosine, as in the fast
// mode of Timothy Lottes' public-domain CRT scalar. The integral of the
// window sets the average exposure before clipping individual highlights.
func raisedCosine(distance float64) float64 {
	const thin = 0.64
	return (0.5 + 0.5*math.Cos(2*math.Pi*min(0.5, distance*thin))) * (2 * thin)
}

func gaussianBeam(distance, width float64) float64 {
	distance2 := distance * distance
	return math.Exp(-distance2/(2*width*width)) * (1 - distance2*distance2) / (2.38 * width)
}

func smoothStep(x float64) float64 {
	x = max(0, min(1, x))
	return x * x * (3 - 2*x)
}

func (r *Renderer) filterRow(output []linearRGB, input []byte) {
	antiRing := r.mode == settings.CRTHyllian
	for x, tap := range r.x {
		output[x] = linearRGB{
			r: horizontalChannel(input, tap, 0, antiRing),
			g: horizontalChannel(input, tap, 1, antiRing),
			b: horizontalChannel(input, tap, 2, antiRing),
		}
	}
}

func horizontalChannel(row []byte, tap horizontalTap, channel int, antiRing bool) uint16 {
	a := toLinear[row[tap.index[0]+channel]]
	b := toLinear[row[tap.index[1]+channel]]
	c := toLinear[row[tap.index[2]+channel]]
	d := toLinear[row[tap.index[3]+channel]]
	w := tap.weight
	value := (a*w[0] + b*w[1] + c*w[2] + d*w[3] + weightUnit/2) / weightUnit
	if antiRing {
		value = max(min(b, c), min(max(b, c), value))
	}
	return uint16(value)
}

func beamIndex(color linearRGB) int {
	// A bright channel is enough to widen the beam on a saturated highlight.
	return int(max(color.r, color.g, color.b)) * beamLevels / (linearMax + 1)
}

func encodeLinear(first, second uint16, weightA, weightB int) byte {
	value := (int(first)*weightA + int(second)*weightB + weightUnit/2) / weightUnit
	return toDisplay[min(linearMax, max(0, value))]
}

var toLinear = func() [256]int {
	var table [256]int
	for i := range table {
		x := float64(i) / 255
		v := x / 12.92
		if x > 0.04045 {
			v = math.Pow((x+0.055)/1.055, 2.4)
		}
		table[i] = int(math.Round(v * linearMax))
	}
	return table
}()

var toDisplay = func() [linearMax + 1]byte {
	var table [linearMax + 1]byte
	for i := range table {
		x := float64(i) / linearMax
		v := 12.92 * x
		if x > 0.0031308 {
			v = 1.055*math.Pow(x, 1/2.4) - 0.055
		}
		table[i] = byte(math.Round(v * 255))
	}
	return table
}()
