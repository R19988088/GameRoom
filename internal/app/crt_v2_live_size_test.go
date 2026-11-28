package app

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestCRTV2LiveSize renders the frame at the size the app actually runs in, so the
// numbers it prints are what the window should show - not a small stand-in.
func TestCRTV2LiveSize(t *testing.T) {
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
		"CURVE_X": 0.1, "CURVE_Y": 0.1, "DIFFUSION": 0, "GAMMA": 2.2,
	} {
		par[k] = v
	}
	const w, h = 1500, 940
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
	x0, x1, y0, y1 := -1, -1, -1, -1
	for x := 0; x < w; x++ {
		if lum(x, h/2) > 130 {
			if x0 < 0 {
				x0 = x
			}
			x1 = x
		}
	}
	for y := 0; y < h; y++ {
		if lum(w/2, y) > 100 {
			if y0 < 0 {
				y0 = y
			}
			y1 = y
		}
	}
	t.Logf("%dx%d: picture box x %d..%d (%.0f wide), y %d..%d (%.0f tall)", w, h, x0, x1, float64(x1-x0), y0, y1, float64(y1-y0))
	steps := []struct {
		name string
		x, y int
	}{
		{"left rim", x0 - 3, h / 2},
		{"left glass 1/4", x0 / 4, h / 2},
		{"left glass 1/2", x0 / 2, h / 2},
		{"left glass 3/4", 3 * x0 / 4, h / 2},
		{"left far", 8, h / 2},
		{"top rim", w / 2, y0 - 3},
		{"top glass 1/2", w / 2, y0 / 2},
		{"top far", w / 2, 8},
		{"bottom rim", w / 2, y1 + 3},
		{"bottom glass 1/2", w / 2, (y1 + h) / 2},
		{"notch corner", x0 + 6, y0 + 6},
		{"picture body", w / 2, h / 2},
	}
	for _, s := range steps {
		t.Logf("%-16s (%4d,%3d) %3d", s.name, s.x, s.y, lum(s.x, s.y))
	}

	// The rim's own band, one line of pixels each side.
	lr, lr2, lr3 := lum(x0-1, h/2), lum(x0-2, h/2), lum(x0-3, h/2)
	t.Logf("left rim band x0-1..-3: %d %d %d", lr, lr2, lr3)
	tr, tr2, tr3 := lum(w/2, y0-1), lum(w/2, y0-2), lum(w/2, y0-3)
	t.Logf("top rim band y0-1..-3: %d %d %d", tr, tr2, tr3)
}
