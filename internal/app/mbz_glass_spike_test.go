package app

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// A spike for the glass chain: does a shader paint into a canvas, and does the
// canvas then reach the frame? Nothing in the app has done a pass into a
// texture yet, so this proves the way before the chain is written.
func TestMBZCanvasSpike(t *testing.T) {
	sh, err := shader.Compile(`package main

func LayerEffect(pos vec2) vec4 {
	return vec4(1.0, 0.0, 0.0, 1.0)
}
`)
	if err != nil {
		t.Fatal(err)
	}
	cv := ui.NewCanvas(16, 16)
	src := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			src.Set(x, y, color.RGBA{0, 0, 255, 255})
		}
	}
	content := ui.NewBitmap(src)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(64, 64).Draw(func(p *ui.Painter, r ui.Rect) {
			fx := sh.Effect(shader.Options{Images: [4]*ui.Bitmap{content}})
			cv.Draw(p, func(cp *ui.Painter) {
				fx.PaintEffect(cp, ui.Rect{W: 16, H: 16}, content, ui.Point{})
			})
			p.Image(cv.Bitmap(), ui.Rect{X: 0, Y: 0, W: 64, H: 64}, ui.FillBox)
		})
	}, 64, 64)
	tt.Frame()
	img := tt.Image()
	if img == nil {
		t.Fatal("no frame")
	}
	r, g, b, _ := img.At(32, 32).RGBA()
	if r < 40000 || g > 4000 || b > 4000 {
		t.Fatalf("canvas did not reach the frame: rgba %d %d %d", r, g, b)
	}
}
