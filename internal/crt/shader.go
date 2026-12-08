// Package crt holds the CRT profiles as one GPU fragment shader shared by
// every host. Hosts without a GPU path hide the CRT option.
package crt

import (
	_ "embed"
	"math"
)

// FragmentShader is the GPU form of the CRT profiles, GLSL ES 1.00 that also
// compiles as desktop GLSL 1.10. Uniforms: uTexture (unfiltered frame, nearest
// sampling), uSource (its size in texels), uMode (1 Lottes Fast, 2 Hyllian,
// 3 Pi) and uStrength (ScanlineStrength for the output height). vTexCoord runs
// 0..1 across the letterboxed viewport, top row at 0.
//
//go:embed shader.glsl
var FragmentShader string

// ScanlineStrength fades scanlines in as each source line gets more than one
// output row and out where the pattern would alias; the CPU path uses the same.
func ScanlineStrength(sourceHeight, outputHeight int) float64 {
	if sourceHeight <= 0 || outputHeight <= 0 {
		return 0
	}
	scale := float64(outputHeight) / float64(sourceHeight)
	strength := smoothStep((scale - 1.05) / 1.25)
	footprint := math.Pi / scale
	return strength * max(0, math.Sin(footprint)/footprint)
}

func smoothStep(x float64) float64 {
	x = max(0, min(1, x))
	return x * x * (3 - 2*x)
}
