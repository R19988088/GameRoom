package app

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestPhosV2Passes shows one canvas of the chain per frame, so each pass can be
// read back on its own: the chain is painted every frame and the frame is then
// covered with the canvas under test, which outlives the frame.
func TestPhosV2Passes(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 320, 224))
	for y := 0; y < 224; y++ {
		for x := 0; x < 320; x++ {
			v := uint8(150 + (x%24)*3 + (y%16)*2)
			src.Set(x, y, color.RGBA{v, v, v, 255})
		}
	}
	bmp := ui.NewBitmap(src)

	const w, h = 480, 270
	a := &App{
		gameBmp: bmp,
		cfg:     config{FilterLevel: "normal", FilterPreset: "phos2"},
		crt:     defaultCRT(),
	}
	for k, v := range map[string]float32{
		"CORNER": 0.3, "REFLECTION": 0.5, "E_OFFSET": 0.6,
		"B_CORNER": 0.5, "FILLET_D": -0.1, "PIC_SCALE_X": 0.9, "PIC_SCALE_Y": 0.9,
		"CURVE_X": 0.1, "CURVE_Y": 0.1, "PIC_SIZE": 1, "PAD_Y": 0, "INT_SCALE": 0,
		"GAMMA": 2.2, "DIFFUSION": 0.33, "LINE_THICKNESS": 0.95, "LINE_OPACITY": 0.95,
		"LINEAR": 0.8, "MASK_INTENSITY": 0.7, "MASK_TYPE": 1, "ss": 1,
	} {
		a.crt[k] = v
	}

	var probe *ui.Canvas
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Absolute().Left(0).Top(0).Width(w).Height(h).Draw(func(p *ui.Painter, r ui.Rect) {
			a.paintPhosV2(p, float32(w), float32(h))
			if probe != nil {
				p.Image(probe.Bitmap(), ui.Rect{W: w, H: h}, ui.FillBox)
			}
		})
	}, w, h)

	shot := func() int {
		img := tt.Image()
		if img == nil {
			return -1
		}
		sum := 0
		for y := 0; y < h; y += 2 {
			for x := 0; x < w; x += 2 {
				r, g, b, _ := img.At(x, y).RGBA()
				sum += int((r + g + b) / 3 / 257)
			}
		}
		return sum / ((w / 2) * (h / 2))
	}

	for i := 0; i < 4; i++ {
		tt.Frame()
	}
	if a.v2ChainFail || a.v2Chain == nil {
		t.Fatalf("chain did not run: %s", a.status)
	}
	ch := a.v2Chain
	for _, c := range []struct {
		name string
		cv   *ui.Canvas
	}{{"ca", ch.ca}, {"pl", ch.pl}, {"dh", ch.dh}, {"dv", ch.dv}} {
		probe = c.cv
		tt.Frame()
		tt.Frame()
		t.Logf("%s mean %d", c.name, shot())
	}
}
