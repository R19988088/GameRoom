package app

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestCRTV2CreaseArc measures the crease around the top-left corner: across the
// notch it walks the ring the pass draws, and compares it with the glass a few
// pixels outside it and with the corner just inside it. A crease reads as a seam
// when it is brighter than both.
func TestCRTV2CreaseArc(t *testing.T) {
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

	// The pass' own geometry in window-height units: aaa is the window's aspect and
	// the picture's box puts its rim at fff.
	aaa := float64(w) / float64(h)
	picW, picH := 0.8036*0.5, 0.5
	fffx, fffy := aaa*0.5*picW, 0.5*picH
	kkk := 0.3 * 0.1
	lllx, llly := fffx-kkk, fffy-kkk
	mmm := kkk + 0.6*0.01

	// at walks out from the notch's point and reads the pixel there.
	at := func(deg float64, r float64) int {
		ra := deg * math.Pi / 180
		ex := lllx + r*math.Cos(ra)
		ey := llly + r*math.Sin(ra)
		return lum(int((0.5-ex/aaa)*float64(w)), int((0.5-ey)*float64(h)))
	}

	ang, ring, out, in := []int{}, []int{}, []int{}, []int{}
	for deg := 0.0; deg <= 90; deg += 5 {
		ang = append(ang, int(deg))
		rv := -1
		for r := mmm - 0.006; r <= mmm+0.006; r += 0.001 {
			if v := at(deg, r); v > rv {
				rv = v
			}
		}
		ring = append(ring, rv)
		out = append(out, at(deg, mmm+0.02))
		in = append(in, at(deg, mmm-0.02))
	}
	t.Logf("angle  : %v", ang)
	t.Logf("inside : %v", in)
	t.Logf("ring   : %v", ring)
	t.Logf("outside: %v", out)

	beats := 0
	for i := range ring {
		if ring[i] > out[i] && ring[i] > in[i] {
			beats++
		}
	}
	t.Logf("the ring beats both neighbours at %d of %d angles", beats, len(ring))
	if beats < len(ring)*2/3 {
		t.Errorf("the crease is not a seam: it beats its neighbours at only %d of %d angles", beats, len(ring))
	}
}
