package app

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestCRTV2ScaleTable runs the same table as the pinned regression at 960x600 with
// 图像尺寸 at 0.5 and at 0.9. The picture's box must follow the recipe, and the
// frame's own numbers - the light on the rim, the middle of the glass, the peak of
// the crease - must not change when the picture does: they belong to the frame.
func TestCRTV2ScaleTable(t *testing.T) {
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
	const w, h = 960, 600
	type res struct {
		size             float64
		x0, x1, y0, y1   int
		rimL, rimT, rimB int
		midL, midT       int
		peak             int
	}
	var got []res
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
			if x < 0 || y < 0 || x >= w || y >= h {
				return -1
			}
			r, g, b, _ := img.At(x, y).RGBA()
			return int((r + g + b) / 3 / 257)
		}
		var r res
		r.size = size
		for x := 0; x < w; x++ {
			if lum(x, h/2) > 130 {
				if r.x0 < 0 || r.x0 == 0 {
					r.x0 = x
				}
				r.x1 = x
			}
		}
		for y := 0; y < h; y++ {
			if lum(w/2, y) > 100 {
				if r.y0 == 0 {
					r.y0 = y
				}
				r.y1 = y
			}
		}
		r.rimL = lum(r.x0-2, h/2)
		r.rimT = lum(w/2, r.y0-2)
		r.rimB = lum(w/2, r.y1+2)
		r.midL = lum(r.x0/2, h/2)
		r.midT = lum(w/2, r.y0/2)

		// The crease peak at the top-left corner.
		aaa := float64(w) / float64(h)
		fffx, fffy := aaa*0.5*(0.8036*size), 0.5*size
		kkk := 0.3 * 0.1
		lllx, llly := fffx-kkk, fffy-kkk
		mmm := kkk + 0.6*0.01
		for deg := 0.0; deg <= 90; deg += 5 {
			for rr := mmm - 0.008; rr <= mmm+0.008; rr += 0.001 {
				ra := deg * math.Pi / 180
				px := int((0.5 - (lllx+rr*math.Cos(ra))/aaa) * float64(w))
				py := int((0.5 - (llly + rr*math.Sin(ra))) * float64(h))
				if v := lum(px, py); v > r.peak {
					r.peak = v
				}
			}
		}
		got = append(got, r)
		t.Logf("PIC_SIZE %.2f: box x %d..%d y %d..%d; rim L %d T %d B %d; glass mid L %d T %d; crease peak %d",
			size, r.x0, r.x1, r.y0, r.y1, r.rimL, r.rimT, r.rimB, r.midL, r.midT, r.peak)

		// The box against the recipe.
		ar := 320.0 / 224.0
		ratio := float64(w) / float64(h)
		rw, rh := 1.0, 1.0
		if ratio > ar {
			rw = ar / ratio
		} else {
			rh = ratio / ar
		}
		rw *= size
		rh *= size
		px0, py0 := (float64(w)-rw*float64(w))*0.5, (float64(h)-rh*float64(h))*0.5
		if math.Abs(float64(r.x0)-px0) > 3 || math.Abs(float64(r.y1)-(py0+rh*float64(h))) > 3 {
			t.Errorf("PIC_SIZE %.2f: box at %d,%d..%d,%d, recipe %.1f..%.1f", size, r.x0, r.y0, r.x1, r.y1, px0, py0+rh*float64(h))
		}
	}
	if len(got) == 2 {
		diff := func(a, b int) int {
			if a > b {
				return a - b
			}
			return b - a
		}
		t.Logf("frame numbers, 0.5 vs 0.9: rim L %d/%d, rim T %d/%d, rim B %d/%d, mid L %d/%d, mid T %d/%d, crease %d/%d",
			got[0].rimL, got[1].rimL, got[0].rimT, got[1].rimT, got[0].rimB, got[1].rimB,
			got[0].midL, got[1].midL, got[0].midT, got[1].midT, got[0].peak, got[1].peak)
		for _, p := range []struct {
			name string
			a, b int
		}{
			{"rim left", got[0].rimL, got[1].rimL},
			{"rim top", got[0].rimT, got[1].rimT},
			{"glass middle left", got[0].midL, got[1].midL},
			{"glass middle top", got[0].midT, got[1].midT},
			{"crease peak", got[0].peak, got[1].peak},
		} {
			if diff(p.a, p.b) > 12 {
				t.Errorf("%s moves with 图像尺寸: %d at 0.5 against %d at 0.9", p.name, p.a, p.b)
			}
		}
	}
}

