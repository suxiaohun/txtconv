//go:build ignore

package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
)

func main() {
	img := image.NewRGBA(image.Rect(0, 0, 512, 512))
	fill := color.RGBA{R: 33, G: 150, B: 243, A: 255}
	for y := 0; y < 512; y++ {
		for x := 0; x < 512; x++ {
			img.Set(x, y, fill)
		}
	}
	f, _ := os.Create("Icon.png")
	defer f.Close()
	png.Encode(f, img)
}
