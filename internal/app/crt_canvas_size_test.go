package app

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestPhosCanvasAcrossSizes reads a small canvas into a bigger one through a
// copy shader: the chain does exactly this (a 320x224 colour-adjust canvas read
// by the window-sized phosphor-line pass), and it is the one case the equal-size
// probe does not cover.
func TestPhosCanvasAcrossSizes(t *testing.T) {
	cp, err := shader.Compile(`package main

func LayerEffect(pos vec2) vec4 {
	uv := pos / rectSize()
	return image0Sample(uv)
}
`)
	if err != nil {
		t.Fatalf("%v", err)
	}

	const aw, ah = 320, 224
	const bw, bh = 480, 270
	src := image.NewRGBA(image.Rect(0, 0, aw, ah))
	for y := 0; y < ah; y++ {
		for x := 0; x < aw; x++ {
			v := uint8(150 + (x%24)*3 + (y%16)*2)
			src.Set(x, y, color.RGBA{v, v, v, 255})
		}
	}
	bmp := ui.NewBitmap(src)
	blankA := blankBitmap(aw, ah)
	blankB := blankBitmap(bw, bh)

	a := ui.NewCanvas(aw, ah)
	b := ui.NewCanvas(bw, bh)

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Absolute().Left(0).Top(0).Width(bw).Height(bh).Draw(func(p *ui.Painter, r ui.Rect) {
			af := cp.Effect(shader.Options{Images: [4]*ui.Bitmap{bmp}})
			a.Draw(p, func(ap *ui.Painter) {
				af.PaintEffect(ap, ui.Rect{W: aw, H: ah}, blankA, ui.Point{})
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
	lo, hi := 255, 0
	for y := 0; y < bh; y += 3 {
		for x := 0; x < bw; x += 3 {
			r, _, _, _ := img.At(x, y).RGBA()
			v := int(r / 257)
			if v < lo {
				lo = v
			}
			if v > hi {
				hi = v
			}
		}
	}
	t.Logf("small canvas read into a big one: red %d..%d", lo, hi)
	if hi < 60 {
		t.Fatalf("a canvas of another size reads back empty: %d..%d", lo, hi)
	}
}
