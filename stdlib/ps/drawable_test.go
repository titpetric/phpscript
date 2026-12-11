package ps_test

import (
	"image"
	"image/color"
	"testing"

	"golang.org/x/image/draw"

	"github.com/titpetric/phpscript/stdlib/ps"
)

func TestDrawable(t *testing.T) {
	t.Parallel()
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	var drawable ps.Drawable = dst

	draw.Draw(drawable, drawable.Bounds(), &image.Uniform{C: color.RGBA{R: 255, A: 255}}, image.Point{}, draw.Src)

	if got, want := dst.At(1, 1), (color.RGBA{R: 255, A: 255}); got != want {
		t.Errorf("pixel = %#v, want %#v", got, want)
	}
}
