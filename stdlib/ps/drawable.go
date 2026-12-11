package ps

import (
	"image"
	"image/color"

	"golang.org/x/image/draw"
)

// Drawable is an image this package can write a pixel into. A handle wraps such
// an image. A wrap copies a decoder that produced something else into a
// Drawable.
type Drawable = draw.Image

func fillRect(dst Drawable, r image.Rectangle, c color.Color) {
	draw.Draw(dst, r, &image.Uniform{c}, image.Point{}, draw.Src)
}

func copyPixels(dst Drawable, src image.Image, at image.Point) {
	draw.Draw(dst, dst.Bounds(), src, at, draw.Src)
}

func resample(dst Drawable, dr image.Rectangle, src image.Image, sr image.Rectangle) {
	draw.CatmullRom.Scale(dst, dr, src, sr, draw.Src, nil)
}
