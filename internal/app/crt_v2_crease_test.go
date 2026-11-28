package app

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestCRTV2CreaseArc measures the crease around all four corners: across each
// notch it walks the ring the pass draws, and compares it with the glass outside
// it and with the corner just inside it. The crease reads as a seam when the ring
// is brighter than both, and all four corners have to come out the same.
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

	// at walks out from the notch's point, in the quadrant ddd picks, and reads
	// the pixel there.
	at := func(sx, sy, deg, r float64) int {
		ra := deg * math.Pi / 180
		ex := lllx + r*math.Cos(ra)
		ey := llly + r*math.Sin(ra)
		return lum(int((0.5+sx*ex/aaa)*float64(w)), int((0.5+sy*ey)*float64(h)))
	}

	type corner struct {
		name string
		sx   float64
		sy   float64
	}
	corners := []corner{{"top-left", -1, -1}, {"top-right", 1, -1}, {"bottom-left", -1, 1}, {"bottom-right", 1, 1}}
	for _, cn := range corners {
		ring, out, in := []int{}, []int{}, []int{}
		for deg := 0.0; deg <= 90; deg += 5 {
			rv := -1
			for r := mmm - 0.006; r <= mmm+0.006; r += 0.001 {
				if v := at(cn.sx, cn.sy, deg, r); v > rv {
					rv = v
				}
			}
			ring = append(ring, rv)
			out = append(out, at(cn.sx, cn.sy, deg, mmm+0.02))
			in = append(in, at(cn.sx, cn.sy, deg, mmm-0.02))
		}
		t.Logf("%s ring   : %v", cn.name, ring)
		t.Logf("%s outside: %v", cn.name, out)
		t.Logf("%s inside : %v", cn.name, in)

		// The seam has to beat the glass outside it everywhere; against the inside it
		// only has to win where the inside is the corner's dark glass, since the two
		// ends of the arc sit over the picture itself.
		beatsOut, beatsIn, notch := 0, 0, 0
		for i := range ring {
			if ring[i] > out[i] {
				beatsOut++
			}
			if in[i] < 150 {
				notch++
				if ring[i] > in[i] {
					beatsIn++
				}
			}
		}
		t.Logf("%s: the ring beats the glass outside at %d of %d angles, the dark notch at %d of %d",
			cn.name, beatsOut, len(ring), beatsIn, notch)
		if beatsOut < 18 || (notch > 0 && beatsIn < notch*4/5) {
			t.Errorf("%s: the crease is not a seam: %d/%d outside, %d/%d on the notch",
				cn.name, beatsOut, len(ring), beatsIn, notch)
		}
	}
}
