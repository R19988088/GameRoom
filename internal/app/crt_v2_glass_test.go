package app

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestCRTV2GlassProfile prints the numbers the glass has to satisfy, so the
// outside of the picture can be judged without looking at it:
//   - against the picture's rim the mirror is at its brightest;
//   - going out to the window's edge it falls away to near black;
//   - the top/bottom margins and the side margins are their own lengths, so they
//     do not come out the same.
func TestCRTV2GlassProfile(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 320, 224))
	for y := 0; y < 224; y++ {
		for x := 0; x < 320; x++ {
			src.Set(x, y, color.RGBA{200, 190, 180, 255})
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
		r, g, b, _ := img.At(x, y).RGBA()
		return int((r + g + b) / 3 / 257)
	}

	// The picture's box: 4:3 in a 16:9 window at PIC_SIZE 0.5.
	pw, ph := 0.8036*0.5*float64(w), 0.5*float64(h)
	px0, py0 := (float64(w)-pw)*0.5, (float64(h)-ph)*0.5
	_, py1 := px0+pw, py0+ph

	t.Logf("picture %.1fx%.1f at %.1f,%.1f", pw, ph, px0, py0)

	// One pixel at a time across each rim, so the seam itself is in the numbers.
	nearL, nearR, nearT, nearB := []int{}, []int{}, []int{}, []int{}
	for d := 0; d < 12; d++ {
		x := int(px0) - d
		if x >= 0 {
			nearL = append(nearL, lum(x, h/2))
		}
		x = int(px0+pw) + d
		if x < w {
			nearR = append(nearR, lum(x, h/2))
		}
		y := int(py0) - d
		if y >= 0 {
			nearT = append(nearT, lum(w/2, y))
		}
		y = int(py0+ph) + d
		if y < h {
			nearB = append(nearB, lum(w/2, y))
		}
	}
	t.Logf("left rim  (-0..-11 px): %v", nearL)
	t.Logf("right rim (+0..+11 px): %v", nearR)
	t.Logf("top rim   (-0..-11 px): %v", nearT)
	t.Logf("bottom rim(+0..+11 px): %v", nearB)

	row := []int{}
	for x := 0; x < w; x += 16 {
		row = append(row, lum(x, h/2))
	}
	t.Logf("row @%d: %v", h/2, row)

	col := []int{}
	for y := 0; y < h; y += 9 {
		col = append(col, lum(w/2, y))
	}
	t.Logf("col @%d: %v", w/2, col)

	sideRim := lum(int(px0)-2, h/2)
	sideOut := lum(4, h/2)
	topRim := lum(w/2, int(py0)-2)
	topOut := lum(w/2, 4)
	botRim := lum(w/2, int(py1)+2)
	botOut := lum(w/2, h-5)

	t.Logf("side: rim %d outer %d; top: rim %d outer %d; bottom: rim %d outer %d",
		sideRim, sideOut, topRim, topOut, botRim, botOut)

	if sideRim < 20 || topRim < 20 {
		t.Errorf("no mirror against the rim: side %d top %d", sideRim, topRim)
	}
	if sideOut > sideRim {
		t.Errorf("the glass did not darken outwards: %d at the edge vs %d at the rim", sideOut, sideRim)
	}
	if topOut > topRim {
		t.Errorf("the glass did not darken outwards (top): %d at the edge vs %d at the rim", topOut, topRim)
	}
	t.Logf("margins: side %.0f px, top %.0f px, bottom %.0f px", px0, py0, float64(h)-py1)
}
