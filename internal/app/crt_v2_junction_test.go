package app

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestCRTV2RimJunction walks the glass two pixels outside the picture's rim, from
// the middle of a side into the corner, and checks the handover: where the flat
// side's mirror ends and the corner's crease begins, the numbers must not drop
// through a cliff or leave a hole.
func TestCRTV2RimJunction(t *testing.T) {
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

	pw, ph := 0.8036*0.5*float64(w), 0.5*float64(h)
	px0, py0 := (float64(w)-pw)*0.5, (float64(h)-ph)*0.5

	// Two pixels above the rim, across the top-left corner and on along the side.
	row := []int{}
	x0 := int(px0) - 12
	for x := x0; x < int(px0)+70; x++ {
		row = append(row, lum(x, int(py0)-2))
	}
	t.Logf("2 px above the rim, x = %d..: %v", x0, row)

	// Two pixels left of the rim, down the same corner.
	col := []int{}
	y0 := int(py0) - 12
	for y := y0; y < int(py0)+70; y++ {
		col = append(col, lum(int(px0)-2, y))
	}
	t.Logf("2 px left of the rim, y = %d..: %v", y0, col)

	check := func(name string, v []int) {
		worstStep, at := 0, 0
		for i := 30; i < len(v)-30; i++ {
			// The seam is a line of light by design, so its own two edges are not
			// counted as cliffs; what must not happen is a step anywhere else.
			if v[i] >= 140 || v[i-1] >= 140 {
				continue
			}
			d := v[i] - v[i-1]
			if d < 0 {
				d = -d
			}
			if d > worstStep {
				worstStep, at = d, i
			}
		}
		t.Logf("%s: biggest step %d at index %d", name, worstStep, at)
		if worstStep > 24 {
			t.Errorf("%s has a cliff: %d levels between neighbouring pixels at index %d", name, worstStep, at)
		}
		for i, lv := range v {
			// the corner band is the cut's own, so it is not walked: only the flat
			// run of the side has to be continuous
			if i < 30 || i > len(v)-31 {
				continue
			}
			if lv < 50 {
				t.Errorf("%s has a hole: %d at index %d", name, lv, i)
				break
			}
		}
	}
	check("along the top", row)
	check("down the left", col)
}


