package app

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestCRTV2GlassTint paints the picture blue along its top and orange along its
// bottom, the way the reference frame is lit, and reads the glass on each face.
// Each face mirrors the rim it faces, so the top glass has to come out blue-dominant
// and the bottom orange-dominant - that is what makes the frame read as one picture
// reflected, and not as a flat grey border.
func TestCRTV2GlassTint(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 320, 224))
	for y := 0; y < 224; y++ {
		for x := 0; x < 320; x++ {
			c := color.RGBA{200, 190, 180, 255}
			switch {
			case y < 24:
				c = color.RGBA{70, 110, 210, 255} // blue along the top
			case y > 200:
				c = color.RGBA{230, 150, 60, 255} // orange along the bottom
			}
			src.Set(x, y, c)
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
	rgb := func(x, y int) (int, int, int) {
		r, g, b, _ := img.At(x, y).RGBA()
		return int(r / 257), int(g / 257), int(b / 257)
	}

	pw, ph := 0.8036*0.5*float64(w), 0.5*float64(h)
	px0, py0 := (float64(w)-pw)*0.5, (float64(h)-ph)*0.5

	// Ten pixels into each face, on its own midline.
	tr, tg, tb := rgb(w/2, int(py0)-10)
	br, bg, bb := rgb(w/2, int(py0+ph)+10)
	lr, lg, lb := rgb(int(px0)-10, h/2)
	t.Logf("top glass     R %d G %d B %d", tr, tg, tb)
	t.Logf("bottom glass  R %d G %d B %d", br, bg, bb)
	t.Logf("left glass    R %d G %d B %d", lr, lg, lb)

	if tb <= tr {
		t.Errorf("the top glass is not blue-dominant: R %d B %d", tr, tb)
	}
	if br <= bb {
		t.Errorf("the bottom glass is not orange-dominant: R %d B %d", br, bb)
	}
	// The bottom face is the shaded one, so it must come out darker overall.
	if br+bb >= tr+tb {
		t.Errorf("the bottom glass is not in shade: %d against the top's %d", br+bb, tr+tb)
	}
}
