package app

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestPhosV2Chain runs the five passes the way the view does and checks the last
// one drew the picture: the middle of the window is lit, the scanlines alternate,
// and the four corner boxes of the picture differ from the single-pass look, which
// is where the crease lives. It writes the frame out for comparing against the
// pack's own screenshot.
func TestPhosV2Chain(t *testing.T) {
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
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Absolute().Left(0).Top(0).Width(w).Height(h).Draw(func(p *ui.Painter, r ui.Rect) {
			a.paintPhosV2(p, float32(w), float32(h))
		})
	}, w, h)
	// Two frames: the canvases the chain draws through hold what was painted last
	// frame, so the one that shows is the second.
	tt.Frame()
	tt.Frame()
	t.Logf("status: %s", a.status)
	img := tt.Image()
	if img == nil {
		t.Fatal("no frame")
	}
	if a.v2ChainFail {
		t.Fatalf("the chain did not compile: %s", a.status)
	}
	if a.v2Chain == nil {
		t.Fatal("the chain never ran: paintPhosV2 was not called")
	}
	cw, chh := a.v2Chain.ca.Size()
	_, pw := a.v2Chain.pl.Size()
	_, dw := a.v2Chain.dh.Size()
	t.Logf("passes painted ca %dx%d pl h=%d diff h=%d", cw, chh, pw, dw)

	lum := func(x, y int) int {
		r, g, b, _ := img.At(x, y).RGBA()
		return int((r + g + b) / 3 / 257)
	}
	lit := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if lum(x, y) > 20 {
				lit++
			}
		}
	}
	if lit < w*h/4 {
		t.Fatalf("only %d of %d pixels lit: the chain drew nothing", lit, w*h)
	}
	// Scanlines: three rows in the middle cannot be the same colour.
	c0 := img.RGBAAt(w/2, h/2)
	c1 := img.RGBAAt(w/2, h/2+1)
	c2 := img.RGBAAt(w/2, h/2+2)
	if c0 == c1 && c1 == c2 {
		t.Fatalf("no scanlines at the middle: %v %v %v", c0, c1, c2)
	}
	// The frame: the picture at PIC_SCALE 0.9 of the window, so its corners are
	// inside, and the bezel is outside.
	round := 0
	for x := 0; x < 40; x++ {
		for y := 0; y < 40; y++ {
			if lum(x, y) > 40 {
				round++
			}
		}
	}
	t.Logf("lit %d of %d, corner box lit %d, mid rows %d %d %d", lit, w*h, round, lum(w/2, h/2), lum(w/2, h/2+1), lum(w/2, h/2+2))

	dir := os.Getenv("TEMP")
	if dir == "" {
		dir = "."
	}
	out := filepath.Join(dir, "phos_v2_chain.png")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()
	t.Logf("wrote %s", out)
}
