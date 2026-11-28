package app

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestPhosCanvasReadable asks the one question the chain depends on: can a pass
// read a canvas painted earlier in the same frame? Canvas A is painted red; a
// copy shader bound to A paints canvas B; B is shown.
func TestPhosCanvasReadable(t *testing.T) {
	cp, err := shader.Compile(`package main

func LayerEffect(pos vec2) vec4 {
	uv := pos / rectSize()
	return image0Sample(uv)
}
`)
	if err != nil {
		t.Fatalf("%v", err)
	}

	const w, h = 64, 64
	red := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			red.Set(x, y, color.RGBA{220, 0, 0, 255})
		}
	}
	redBmp := ui.NewBitmap(red)
	blank := blankBitmap(w, h)

	a := ui.NewCanvas(w, h)
	b := ui.NewCanvas(w, h)

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(w, h).Draw(func(p *ui.Painter, r ui.Rect) {
			af := cp.Effect(shader.Options{
				Images:          [4]*ui.Bitmap{redBmp},
				MaxSampleOffset: ui.Point{X: 1, Y: 1},
			})
			a.Draw(p, func(ap *ui.Painter) {
				af.PaintEffect(ap, ui.Rect{W: w, H: h}, redBmp, ui.Point{})
			})
			bfx := cp.Effect(shader.Options{
				Images:          [4]*ui.Bitmap{a.Bitmap()},
				MaxSampleOffset: ui.Point{X: 1, Y: 1},
			})
			b.Draw(p, func(bp *ui.Painter) {
				bfx.PaintEffect(bp, ui.Rect{W: w, H: h}, blank, ui.Point{})
			})
			p.Image(b.Bitmap(), ui.Rect{W: w, H: h}, ui.FillBox)
		})
	}, w, h)
	tt.Frame()
	tt.Frame()
	img := tt.Image()
	if img == nil {
		t.Fatal("no frame")
	}
	r, g, bb, _ := img.At(w/2, h/2).RGBA()
	t.Logf("canvas read back: %d %d %d", r/257, g/257, bb/257)
	if r/257 < 100 || g/257 > 40 {
		t.Fatalf("a pass cannot read a canvas painted this frame: %d %d %d", r/257, g/257, bb/257)
	}
}
