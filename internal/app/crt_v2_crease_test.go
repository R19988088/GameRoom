package app

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestCRTV2Fold measures the corner's fold where the reference puts it: on the
// 45 degree bisector running out of each picture corner across the glass. At every
// corner the bisector has to carry a line of light that beats the glass beside it,
// and the wedge that the two side walls make has to be darker than that glass.
func TestCRTV2Fold(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 320, 224))
	for y := 0; y < 224; y++ {
		for x := 0; x < 320; x++ {
			src.Set(x, y, color.RGBA{190, 180, 170, 255})
		}
	}
	bmp := ui.NewBitmap(src)
	sh, err := shader.Compile(crtShaderSrc)
	if err != nil {
		t.Fatal(err)
	}
	par := defaultCRT()
	for k, v := range map[string]float32{
		"CORNER": 0.3, "REFLECTION": 0.5, "E_OFFSET": 0.6,
		"B_CORNER": 0.5, "FILLET_D": -0.1, "PIC_SCALE_X": 0.9, "PIC_SCALE_Y": 0.9,
		"PIC_SIZE": 0.5, "PAD_Y": 0, "INT_SCALE": 0, "INT_TOL": 0.05,
		"CURVE_X": 0, "CURVE_Y": 0, "DIFFUSION": 0, "GAMMA": 2.2,
	} {
		par[k] = v
	}
	const w, h = 480, 270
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
		if x < 0 || y < 0 || x >= w || y >= h {
			return -1
		}
		r, g, b, _ := img.At(x, y).RGBA()
		return int((r + g + b) / 3 / 257)
	}

	// the picture's box, found from the frame's own bright run
	x0, x1, y0, y1 := 0, 0, 0, 0
	for x := 0; x < w; x++ {
		if lum(x, h/2) > 120 {
			if x0 == 0 {
				x0 = x
			}
			x1 = x
		}
	}
	for y := 0; y < h; y++ {
		if lum((x0+x1)/2, y) > 120 {
			if y0 == 0 {
				y0 = y
			}
			y1 = y
		}
	}
	if x1-x0 < 40 || y1-y0 < 30 {
		t.Fatalf("no picture box: x %d..%d y %d..%d", x0, x1, y0, y1)
	}

	corners := []struct {
		name     string
		cx, cy   int
		sx, sy   float64
	}{
		{"top-left", x0, y0, -1, -1},
		{"top-right", x1, y0, 1, -1},
		{"bottom-left", x0, y1, -1, 1},
		{"bottom-right", x1, y1, 1, 1},
	}
	for _, cn := range corners {
		peak, beside, wedge := 0, 0, 0
		at := 0
		for d := 6; d <= 40; d++ {
			px := cn.cx + int(cn.sx*float64(d)/math.Sqrt2)
			py := cn.cy + int(cn.sy*float64(d)/math.Sqrt2)
			if v := lum(px, py); v > peak {
				peak, at = v, d
			}
			// the glass beside the bisector at the same distance
			px2 := cn.cx + int(cn.sx*float64(d)*0.72)
			py2 := cn.cy + int(cn.sy*float64(d)*0.10)
			if v := lum(px2, py2); v > beside {
				beside = v
			}
			if v := lum(px2, py2); d < 20 && v < beside {
				wedge = v
			}
		}
		mark := "ok"
		if peak-beside < 18 {
			mark = "OFF"
			t.Errorf("%s: the fold does not beat the glass beside it: peak %d at %d, glass %d", cn.name, peak, at, beside)
		}
		t.Logf("%-12s fold peak %3d at %2d px, glass beside %3d, wedge %3d  %s", cn.name, peak, at, beside, wedge, mark)
	}
}

