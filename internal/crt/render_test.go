package crt

import (
	"bytes"
	"image"
	"testing"

	"pinballfantasies/internal/settings"
)

func TestProfilesPreserveSourceAndUseDrawable(t *testing.T) {
	parent := image.NewRGBA(image.Rect(0, 0, 78, 64))
	source := parent.SubImage(image.Rect(3, 5, 75, 58)).(*image.RGBA)
	for y := source.Rect.Min.Y; y < source.Rect.Max.Y; y++ {
		for x := source.Rect.Min.X; x < source.Rect.Max.X; x++ {
			offset := source.PixOffset(x, y)
			copy(source.Pix[offset:], []byte{byte(x * 13), byte(y * 17), byte((x + y) * 9), 255})
		}
	}
	original := bytes.Clone(parent.Pix)
	var renderer Renderer
	drawable := image.Pt(250, 143)
	seen := make(map[string]settings.CRTMode)
	for _, profile := range []settings.CRTMode{settings.CRTLottesFast, settings.CRTHyllian, settings.CRTPiLite} {
		frame := renderer.Frame(source, drawable, profile)
		if frame.Rect.Size() != image.Pt(194, 143) {
			t.Fatalf("profile %d raster size = %v", profile, frame.Rect.Size())
		}
		pixels := string(frame.Pix)
		if prior, duplicate := seen[pixels]; duplicate {
			t.Fatalf("profiles %d and %d produced the same raster", prior, profile)
		}
		seen[pixels] = profile
		if renderer.Frame(source, drawable, profile) != frame {
			t.Fatalf("profile %d did not reuse its presentation buffer", profile)
		}
	}
	if raw := renderer.Frame(source, drawable, settings.CRTOff); raw != source || !bytes.Equal(parent.Pix, original) {
		t.Fatal("turning CRT off must return the original, untouched frame")
	}
}

func TestCRTSelectorAspectAndRasterBudget(t *testing.T) {
	if got := rasterSize(image.Pt(640, 240), image.Pt(1280, 720)); got != image.Pt(960, 720) {
		t.Fatalf("selector pixel aspect lost: %v", got)
	}
	if got := rasterSize(image.Pt(320, 609), image.Pt(7680, 4320)); got.X*got.Y > maxPixels {
		t.Fatalf("full table raster exceeded budget: %v", got)
	}
	var renderer Renderer
	src := image.NewRGBA(image.Rect(0, 0, 8, 8))
	frame := renderer.Frame(src, image.Pt(8, 8), settings.CRTLottesFast)
	if !bytes.Equal(frame.Pix[:4], []byte{0, 0, 0, 255}) {
		t.Fatal("CRT must preserve black and output opacity")
	}
}

func BenchmarkCRTFullTable(b *testing.B) {
	src := image.NewRGBA(image.Rect(0, 0, 320, 609))
	for i := range src.Pix {
		src.Pix[i] = byte(i * 29)
	}
	for _, profile := range []struct {
		name string
		mode settings.CRTMode
	}{{"LottesFast", settings.CRTLottesFast}, {"Hyllian", settings.CRTHyllian}, {"PiLite", settings.CRTPiLite}} {
		b.Run(profile.name, func(b *testing.B) {
			var renderer Renderer
			drawable := image.Pt(1080, 1920)
			renderer.Frame(src, drawable, profile.mode)
			b.ReportAllocs()
			for b.Loop() {
				renderer.Frame(src, drawable, profile.mode)
			}
		})
	}
}

func TestCRTRasterIsIntegerFractionOfScreen(t *testing.T) {
	// 4K: the 640x480 logical frame fills 2880x2160; the raster is exactly half.
	if got := rasterSize(image.Pt(640, 240), image.Pt(3840, 2160)); got != image.Pt(1440, 1080) {
		t.Fatalf("4K raster = %v", got)
	}
	// 1080p is filtered at the size it is shown.
	if got := rasterSize(image.Pt(320, 240), image.Pt(1920, 1080)); got != image.Pt(1440, 1080) {
		t.Fatalf("1080p raster = %v", got)
	}
}

func TestCRTReusesUnchangedSource(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 16, 12))
	var renderer Renderer
	drawable := image.Pt(64, 48)
	first := bytes.Clone(renderer.Frame(src, drawable, settings.CRTLottesFast).Pix)
	if !bytes.Equal(renderer.Frame(src, drawable, settings.CRTLottesFast).Pix, first) {
		t.Fatal("unchanged source changed the raster")
	}
	for i := range src.Pix {
		src.Pix[i] = 255
	}
	if bytes.Equal(renderer.Frame(src, drawable, settings.CRTLottesFast).Pix, first) {
		t.Fatal("a changed source reused the previous raster")
	}
}
