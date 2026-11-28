package app

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestMBZScreenDraws renders the Mega Bezel screen on the CPU and checks it
// draws a picture rather than nothing: the tube is lit, the lines alternate, and
// the band outside the tube stays black. The PNG it writes is the frame itself,
// for comparing with RetroArch's pass 32 without guessing from memory.
func TestMBZScreenDraws(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 320, 224))
	for y := 0; y < 224; y++ {
		for x := 0; x < 320; x++ {
			src.Set(x, y, color.RGBA{uint8(40 + x%200), uint8(40 + y%180), 220, 255})
		}
	}
	bmp := ui.NewBitmap(src)

	sh, err := shader.Compile(mbzScreenSrc)
	if err != nil {
		t.Fatalf("%v", err)
	}
	a := &App{
		gameBmp:   bmp,
		mbzShader: sh,
		cfg:       config{FilterLevel: "normal", FilterPreset: "mbz"},
		crt:       crtParams{"PIC_SIZE": 0.5, "PAD_Y": 0, "INT_SCALE": 0, "INT_TOL": 0.05},
	}
	const w, h = 320, 180
	fx, ok := a.crtEffect(w, h)
	if !ok {
		t.Fatal("the screen effect did not build")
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
	var lit, black int
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r+g+b > 3*2000 {
				lit++
			} else {
				black++
			}
		}
	}
	if lit < w*h/20 {
		t.Fatalf("only %d of %d pixels lit: the tube is black", lit, w*h)
	}
	// The single pass masks the band: it is the tube alone.
	if black < w*h/2 {
		t.Fatalf("the band outside the tube is not masked: %d of %d black", black, w*h)
	}

	// A scanline pair inside the picture must differ: the beam is drawn.
	cx, cy := w/2, h/2
	c0 := img.RGBAAt(cx, cy)
	c1 := img.RGBAAt(cx, cy+1)
	if c0 == c1 && img.RGBAAt(cx, cy+2) == c1 {
		t.Fatalf("three rows the same colour: no scanlines at %v", c0)
	}

	dir := os.Getenv("TEMP")
	if dir == "" {
		dir = "."
	}
	out := filepath.Join(dir, "mbz_screen.png")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()
	t.Logf("wrote %s (lit %d of %d)", out, lit, w*h)
}
