package app

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestCRTV2Regression pins the v2 glass and crease to one table of numbers, so any
// later change that moves the look shows up as a number off its row rather than as
// "roughly the same". It renders one frame at 480x270 with 图像尺寸 at 0.5 and
// reads: the picture's box, each face's rim and far value, the middle of the
// glass, the notch of each corner and the peak of its crease.
func TestCRTV2Regression(t *testing.T) {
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

	// The picture's box, found in the frame rather than assumed.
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
	t.Logf("picture box in the frame: x %d..%d, y %d..%d", x0, x1, y0, y1)

	type row struct {
		name   string
		got    int
		expect int
		tol    int
	}
	rows := []row{
		{"left rim (1 px out)", lum(x0-2, h/2), 104, 8},
		{"right rim (1 px out)", lum(x1+2, h/2), 104, 8},
		{"top rim (1 px out)", lum(w/2, y0-2), 103, 8},
		{"bottom rim (1 px out)", lum(w/2, y1+2), 88, 8},
		{"left glass middle", lum(x0/2, h/2), 90, 8},
		{"top glass middle", lum(w/2, y0/2), 92, 8},
		{"bottom glass middle", lum(w/2, (y1+h)/2), 74, 10},
		{"left far edge", lum(6, h/2), 60, 20},
		{"top far edge", lum(w/2, 6), 86, 12},
		{"picture body", lum(w/2, h/2), 137, 8},
	}
	bad := 0
	for _, r := range rows {
		delta := r.got - r.expect
		if delta < 0 {
			delta = -delta
		}
		mark := "ok"
		if delta > r.tol {
			mark = "OFF"
			bad++
		}
		t.Logf("%-22s %3d  (pinned %3d ±%2d)  %s", r.name, r.got, r.expect, r.tol, mark)
	}

	// Each corner: the notch a couple of pixels inside it, and the peak of the crease
	// on the ring.
	aaa := float64(w) / float64(h)
	fffx, fffy := aaa*0.5*(0.8036*0.5), 0.5*0.5
	kkk := 0.3 * 0.1
	lllx, llly := fffx-kkk, fffy-kkk
	mmm := kkk + 0.6*0.01
	corners := []struct {
		name string
		sx   float64
		sy   float64
		notch    int
		notchTol int
		peakMin  int
		peakMax  int
	}{
		{"top-left", -1, -1, 122, 12, 215, 250},
		{"top-right", 1, -1, 122, 12, 215, 250},
		{"bottom-left", -1, 1, 122, 12, 195, 235},
		{"bottom-right", 1, 1, 122, 12, 195, 235},
	}
	for _, cn := range corners {
		// The corner itself: the darkest pixel on the diagonal from the picture's
		// corner inwards, which is the cut color-adjust makes and the shade PP puts
		// over it.
		dark := 255
		for d := 0; d <= 14; d++ {
			px := x0 + d
			if cn.sx > 0 {
				px = x1 - d
			}
			py := y0 + d
			if cn.sy > 0 {
				py = y1 - d
			}
			if v := lum(px, py); v >= 0 && v < dark {
				dark = v
			}
		}
		in := dark
		peak, at := 0, ""
		for deg := 0.0; deg <= 90; deg += 5 {
			for r := mmm - 0.008; r <= mmm+0.008; r += 0.001 {
				ra := deg * math.Pi / 180
				px := int((0.5 + cn.sx*(lllx+r*math.Cos(ra))/aaa) * float64(w))
				py := int((0.5 + cn.sy*(llly+r*math.Sin(ra))) * float64(h))
				if v := lum(px, py); v > peak {
					peak, at = v, fmt.Sprintf("%.0f deg", deg)
				}
			}
		}
		d := in - cn.notch
		if d < 0 {
			d = -d
		}
		mark := "ok"
		if d > cn.notchTol || peak < cn.peakMin || peak > cn.peakMax {
			mark = "OFF"
			bad++
		}
		t.Logf("%-12s notch %3d (pinned %3d ±%d), crease peak %3d at %-7s (pinned %d..%d)  %s",
			cn.name, in, cn.notch, cn.notchTol, peak, at, cn.peakMin, cn.peakMax, mark)
	}

	if x0 < 140 || x0 > 147 || y0 < 64 || y0 > 71 {
		t.Errorf("the picture's box moved: x %d, y %d", x0, y0)
	}
	if bad > 0 {
		t.Errorf("%d rows are off the pinned table", bad)
	}
}






