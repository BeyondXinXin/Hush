package main

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

func TestIconFootprint(t *testing.T) {
	for _, size := range windowsIconSizes {
		data, err := iconPNG(size)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		var ink image.Rectangle
		for y := range size {
			for x := range size {
				r, g, b, a := img.At(x, y).RGBA()
				if a >= 0x8000 {
					ink = ink.Union(image.Rect(x, y, x+1, y+1))
					if !(r < g && g < b) {
						t.Fatalf("%d px icon contains a non-blue pixel at (%d,%d)", size, x, y)
					}
				}
			}
		}
		// Allow a pixel at the slanted tips when rasterizing the narrower H.
		padX, padY := (7*size+32)/64, (4*size+32)/64
		want := image.Rect(padX, padY, size-padX, size-padY)
		if ink.Dx() >= ink.Dy() || !ink.In(want.Inset(-1)) || !want.Inset(1).In(ink) {
			t.Errorf("%d px icon has visible bounds %v, want within one pixel of %v", size, ink, want)
		}
		// Both open spaces and the cut ends must let the list background through.
		for _, point := range []image.Point{
			{X: 0, Y: size / 2}, {X: size - 1, Y: size / 2},
			{X: size / 2, Y: size / 8}, {X: size / 2, Y: 7 * size / 8},
			{X: size / 16, Y: size / 16}, {X: size - 1 - size/16, Y: size - 1 - size/16},
		} {
			if _, _, _, a := img.At(point.X, point.Y).RGBA(); a != 0 {
				t.Errorf("%d px icon has a background at %v", size, point)
			}
		}
	}
}
