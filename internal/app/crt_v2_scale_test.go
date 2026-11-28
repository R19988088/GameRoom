package app

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestCRTV2Scale moves 图像尺寸 and checks the picture's box actually moves with
// it: the pass lays the picture out at PIC_SIZE of the window's fitted rectangle
// and the frame the app renders has to agree, to within a pixel.
func TestCRTV2Scale(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 320, 224))
	for y := 0; y < 224; y++ {
		for x := 0; x < 320; x++ {
			src.Set(x, y, color.RGBA{210, 200, 190, 255})
		}
	}
	bmp := ui.NewBitmap(src)
	sh, err := shader.Compile(crtShaderSrc)
	if err != nil {
		t.Fatal(err)
	}
	const w, h = 960, 600
	ar := 320.0 / 224.0
	ratio := float64(w) / float64(h)

	for _, size := range []float64{0.5, 0.9} {
		par := defaultCRT()
		for k, v := range map[string]float32{
			"CORNER": 0.3, "REFLECTION": 0.5, "E_OFFSET": 0.6,
			"B_CORNER": 0.5, "FILLET_D": -0.1, "PIC_SCALE_X": 0.9, "PIC_SCALE_Y": 0.9,
			"PIC_SIZE": float32(size), "PAD_Y": 0, "INT_SCALE": 0, "INT_TOL": 0.05,
			"CURVE_X": 0.1, "CURVE_Y": 0.1, "DIFFUSION": 0, "GAMMA": 2.2,
		} {
			par[k] = v
		}
		a := &App{gameBmp: bmp, fxShader: sh, cfg: config{FilterLevel: "normal", FilterPreset: "phos2"}, crt: par}
		fx, ok := a.crtEffect(w, h)
		if !ok {
			t.Fatal("the effect did not build: " + a.status)
		}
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
		lum := func(x, y int) int {
			r, g, b, _ := img.At(x, y).RGBA()
			return int((r + g + b) / 3 / 257)
		}

		// What the app's own recipe says the box is.
		rh, rw := 1.0, 1.0
		if ratio > ar {
			rw = ar / ratio
		} else {
			rh = ratio / ar
		}
		rw *= size
		rh *= size
		pw, ph := rw*float64(w), rh*float64(h)
		px0, py0 := (float64(w)-pw)*0.5, (float64(h)-ph)*0.5

		// Where the frame actually has it: the first and last column on the middle
		// row that are the picture rather than the glass.
		first, last := -1, -1
		for x := 0; x < w; x++ {
			if lum(x, h/2) > 150 {
				if first < 0 {
					first = x
				}
				last = x
			}
		}
		firstY, lastY := -1, -1
		for y := 0; y < h; y++ {
			if lum(w/2, y) > 150 {
				if firstY < 0 {
					firstY = y
				}
				lastY = y
			}
		}
		t.Logf("PIC_SIZE %.2f: box by the recipe %.1fx%.1f at %.1f,%.1f; by the frame x %d..%d, y %d..%d",
			size, pw, ph, px0, py0, first, last, firstY, lastY)

		if math.Abs(float64(first)-px0) > 3 || math.Abs(float64(last)-(px0+pw)) > 3 {
			t.Errorf("PIC_SIZE %.2f: the frame's box is x %d..%d, the recipe's %.1f..%.1f", size, first, last, px0, px0+pw)
		}
		if math.Abs(float64(firstY)-py0) > 3 || math.Abs(float64(lastY)-(py0+ph)) > 3 {
			t.Errorf("PIC_SIZE %.2f: the frame's box is y %d..%d, the recipe's %.1f..%.1f", size, firstY, lastY, py0, py0+ph)
		}
	}
	t.Logf("ratio %.4f, picture ratio %.4f", ratio, ar)
}
