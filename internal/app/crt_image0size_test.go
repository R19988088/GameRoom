package app

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestPhosImage0Size prints what image0Size() says about a canvas read as an
// effect's image: red is its width in thousands, green its height. A pass that
// divides by it reads nothing when it comes back zero.
func TestPhosImage0Size(t *testing.T) {
	cp, err := shader.Compile(`package main

func LayerEffect(pos vec2) vec4 {
	s := image0Size()
	return vec4(s.x/1000.0, s.y/1000.0, 1.0, 1.0)
}
`)
	if err != nil {
		t.Fatalf("%v", err)
	}

	const aw, ah = 320, 224
	const bw, bh = 32, 32
	src := image.NewRGBA(image.Rect(0, 0, aw, ah))
	for y := 0; y < ah; y++ {
		for x := 0; x < aw; x++ {
			src.Set(x, y, color.RGBA{200, 200, 200, 255})
		}
	}
	bmp := ui.NewBitmap(src)
	blankB := blankBitmap(bw, bh)

	a := ui.NewCanvas(aw, ah)
	b := ui.NewCanvas(bw, bh)

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Absolute().Left(0).Top(0).Width(bw).Height(bh).Draw(func(p *ui.Painter, r ui.Rect) {
			a.Draw(p, func(ap *ui.Painter) {
				ap.Image(bmp, ui.Rect{W: aw, H: ah}, ui.FillBox)
			})
			bf := cp.Effect(shader.Options{Images: [4]*ui.Bitmap{a.Bitmap()}})
			b.Draw(p, func(bp *ui.Painter) {
				bf.PaintEffect(bp, ui.Rect{W: bw, H: bh}, blankB, ui.Point{})
			})
			p.Image(b.Bitmap(), ui.Rect{W: bw, H: bh}, ui.FillBox)
		})
	}, bw, bh)
	tt.Frame()
	tt.Frame()
	img := tt.Image()
	if img == nil {
		t.Fatal("no frame")
	}
	m := img.RGBAAt(bw/2, bh/2)
	t.Logf("image0Size of the canvas: %d %d %d", m.R, m.G, m.B)
	t.Logf("raw pixel: %v", m)
}
