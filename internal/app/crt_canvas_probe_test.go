package app

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestPhosCanvasPass is the smallest possible chain: one canvas, one pass,
// painted through PaintEffect and shown as an image, all in one frame. It tells
// whether a canvas pass shows up at all, before the whole chain is blamed.
func TestPhosCanvasPass(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 320, 224))
	for y := 0; y < 224; y++ {
		for x := 0; x < 320; x++ {
			src.Set(x, y, color.RGBA{180, 180, 180, 255})
		}
	}
	bmp := ui.NewBitmap(src)
	sh, err := shader.Compile(crtCASrc)
	if err != nil {
		t.Fatalf("%v", err)
	}
	fx := sh.Effect(shader.Options{
		Uniforms: map[string]any{
			"NTSCintensity": 0.0, "BLK": 0.0, "EXPOSURE": 1.0, "CT": 0.0,
			"CORNER": 0.3, "CPOY": 0.0, "PPOY": 0.0,
			"CAK": 1.7778, "CAW": 1.0 / 320, "CAH": 224.0, "CASW": 1.0 / 224,
		},
		Images:          [4]*ui.Bitmap{bmp},
		MaxSampleOffset: ui.Point{X: 1, Y: 1},
	})
	const w, h = 320, 224
	var cv *ui.Canvas
	var blank *ui.Bitmap
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(w, h).Draw(func(p *ui.Painter, r ui.Rect) {
			if cv == nil {
				cv = ui.NewCanvas(w, h)
				blank = blankBitmap(w, h)
			}
			cv.Draw(p, func(cp *ui.Painter) {
				fx.PaintEffect(cp, ui.Rect{W: w, H: h}, blank, ui.Point{})
			})
			p.Image(cv.Bitmap(), ui.Rect{W: w, H: h}, ui.FillBox)
		})
	}, w, h)
	tt.Frame()
	img := tt.Image()
	if img == nil {
		t.Fatal("no frame")
	}
	r, g, b, _ := img.At(w/2, h/2).RGBA()
	t.Logf("canvas pass middle %d %d %d", r/257, g/257, b/257)
	if r+g+b == 0 {
		t.Fatalf("the canvas pass drew nothing")
	}
}
