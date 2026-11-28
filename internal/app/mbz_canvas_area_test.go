package app

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// A canvas bigger than the box that draws it: does the effect cover all of it?
func TestMBZCanvasArea(t *testing.T) {
	const w, h = 240, 135
	const pw, ph = 400, 300
	src := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			src.Set(x, y, color.RGBA{255, 255, 255, 255})
		}
	}
	bmp := ui.NewBitmap(src)
	sh, err := shader.Compile(mbzLinearSrc)
	if err != nil {
		t.Fatal(err)
	}
	cv := ui.NewCanvas(pw, ph)
	fx := sh.Effect(shader.Options{Images: [4]*ui.Bitmap{bmp}})
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(w, h).Draw(func(p *ui.Painter, r ui.Rect) {
			cv.Draw(p, func(cp *ui.Painter) {
				cp.Fill(ui.Rect{W: pw, H: ph}, ui.Hex("#ff0000"), 0)
				fx.PaintEffect(cp, ui.Rect{W: pw, H: ph}, bmp, ui.Point{})
			})
			p.Image(cv.Bitmap(), ui.Rect{W: w, H: h}, ui.FillBox)
		})
	}, w, h)
	tt.Frame()
	img := tt.Image()
	if img == nil {
		t.Fatal("no frame")
	}
	var red, white int
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r > 0xff00 && g < 0x1000 && b < 0x1000 {
				red++
			}
			if r+g+b > 3*0x8000 {
				white++
			}
		}
	}
	t.Logf("canvas %dx%d in box %dx%d: red=%d white=%d of %d", pw, ph, w, h, red, white, w*h)
}
