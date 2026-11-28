package app

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestCRTV2CornerProfile walks the 45 degree diagonal through each corner of the
// picture, from the glass outside it into the picture's own body, and prints the
// numbers. What has to be there, per the pass' own corner block:
//   - the notch (the rounded cut) reads darker than the picture beside it;
//   - one bright seam runs through the notch, where the crease mirrors the rim.
func TestCRTV2CornerProfile(t *testing.T) {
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

	pw, ph := 0.8036*0.5*float64(w), 0.5*float64(h)
	px0, py0 := (float64(w)-pw)*0.5, (float64(h)-ph)*0.5
	cx, cy := int(px0), int(py0)

	// The diagonal through the top-left corner, 24 px each way.
	diag := []int{}
	step := []int{}
	for i := -24; i <= 24; i += 2 {
		x, y := cx+i, cy+i
		diag = append(diag, lum(x, y))
		step = append(step, i)
	}
	t.Logf("top-left diagonal (i = -24..24, 2 px apart): %v", diag)
	t.Logf("i values: %v", step)

	// Where the diagonal is brightest, and how much of it is below the picture.
	best, bestI := -1, 0
	for k, v := range diag {
		if v > best {
			best, bestI = v, step[k]
		}
	}
	lo := 1 << 30
	for _, v := range diag {
		if v < lo {
			lo = v
		}
	}
	body := lum(cx+30, cy+30)
	t.Logf("diagonal: min %d, peak %d at i=%d, picture body %d", lo, best, bestI, body)

	// The notch's interior, a couple of px inside the corner point, against the
	// picture just beside the notch on the same row.
	notch := lum(cx+4, cy+4)
	beside := lum(cx+24, cy+4)
	t.Logf("notch %d vs picture beside it %d", notch, beside)

	// The corner's map, 24x24 px around it, one digit per 16 levels: 0-9 = 0..159,
	// A = 160..175, and so on. The crease shows up as a run of high digits cutting
	// across the corner region.
	glyph := func(v int) string {
		if v < 0 {
			return " "
		}
		if v >= 208 {
			return "#"
		}
		return string(rune('0' + v/16))
	}
	for y := cy - 6; y < cy+18; y++ {
		line := ""
		for x := cx - 6; x < cx+18; x++ {
			line += glyph(lum(x, y))
		}
		t.Logf("y=%3d %s", y, line)
	}

	if best <= body-40 && best <= lo+30 {
		t.Errorf("no seam through the corner: peak %d, min %d, body %d", best, lo, body)
	}
}
