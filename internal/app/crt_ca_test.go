package app

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestPhosCAPass checks the first pass on its own, drawn as an ordinary effect
// over an image, which is the path the chain's PaintEffect takes.
func TestPhosCAPass(t *testing.T) {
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
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(w, h).Children(func() {
			ui.Image(c, bmp).Absolute().Left(0).Top(0).Width(w).Height(h).Fit(ui.FillBox)
		}).Effect(fx)
	}, w, h)
	tt.Frame()
	img := tt.Image()
	if img == nil {
		t.Fatal("no frame")
	}
	r, g, b, _ := img.At(w/2, h/2).RGBA()
	t.Logf("colour adjust middle %d %d %d, corner %v", r/257, g/257, b/257, img.At(2, 2))
	if r+g+b == 0 {
		t.Fatalf("color-adjust drew black")
	}
}
