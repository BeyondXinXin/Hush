// Command winres regenerates the workbench logo and Windows executable resources.
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"

	"golang.org/x/image/vector"
)

// Include both Windows icon metrics at 100%, 125%, 150%, 175% and 200% DPI.
var windowsIconSizes = []int{16, 20, 24, 28, 32, 40, 48, 56, 64, 128, 256}

func main() {
	logo, err := iconPNG(256)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("../../internal/icons/logo.png", logo, 0644); err != nil {
		log.Fatal(err)
	}
	data, err := winresSyso()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("hush_windows_amd64.syso", data, 0644); err != nil {
		log.Fatal(err)
	}
}

func iconImages() ([][]byte, error) {
	var images [][]byte
	for _, size := range windowsIconSizes {
		img, err := iconPNG(size)
		if err != nil {
			return nil, err
		}
		images = append(images, img)
	}
	return images, nil
}

func iconPNG(size int) ([]byte, error) {
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	r := vector.NewRasterizer(size, size)
	scale := float32(size) / 64
	move := func(x, y float32) { r.MoveTo(x*scale, y*scale) }
	line := func(x, y float32) { r.LineTo(x*scale, y*scale) }
	curve := func(cx, cy, x, y float32) { r.QuadTo(cx*scale, cy*scale, x*scale, y*scale) }
	fill := func(c color.RGBA) {
		r.ClosePath()
		r.Draw(dst, dst.Bounds(), image.NewUniform(c), image.Point{})
		r.Reset(size, size)
	}
	// The short crossbar overlaps the stems to keep the joins solid at 16 px.
	move(18, 34)
	line(46, 21)
	line(46, 30)
	line(18, 43)
	fill(color.RGBA{0, 137, 210, 255})

	// In the 64-unit drawing the H occupies 50 by 56, centered in the icon.
	move(7, 18)
	curve(7, 16.5, 8.5, 15.5)
	line(17.5, 10)
	curve(20, 8.5, 20, 11.5)
	line(20, 51.5)
	curve(20, 53, 18.5, 54)
	line(11, 59)
	curve(9.5, 60, 8.5, 60)
	line(7.5, 60)
	curve(7, 60, 7, 59.5)
	fill(color.RGBA{0, 117, 183, 255})

	move(57, 46)
	curve(57, 47.5, 55.5, 48.5)
	line(46.5, 54)
	curve(44, 55.5, 44, 52.5)
	line(44, 12.5)
	curve(44, 11, 45.5, 10)
	line(53, 5)
	curve(54.5, 4, 55.5, 4)
	line(56.5, 4)
	curve(57, 4, 57, 4.5)
	fill(color.RGBA{35, 168, 242, 255})
	var out bytes.Buffer
	err := png.Encode(&out, dst)
	return out.Bytes(), err
}
