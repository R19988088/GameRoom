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

// The whole glass as the app itself runs it — paintGlass, not a copy of it:
// 30+32 (viewport) → 33 (800×600) → 34 across → 35 down → 36 128×128,
// 37 12×12 → 38 over the window. The picture must come through the tube and
// the reflection must reach the band on all four sides, or "lit only in one
// corner" shows up as a number here.
func TestMBZGlassChain(t *testing.T) {
	const w, h = 240, 135
	src := image.NewRGBA(image.Rect(0, 0, 320, 224))
	for y := 0; y < 224; y++ {
		for x := 0; x < 320; x++ {
			src.Set(x, y, color.RGBA{uint8(40 + x%200), uint8(40 + y%180), 220, 255})
		}
	}

	a := &App{
		cfg:        config{FilterPreset: "mbz", FilterLevel: "full"},
		crt:        defaultCRT(),
		gameBmp:    ui.NewBitmap(src),
		gameImg:    src,
		gameFrames: 1,
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(w, h).Draw(func(p *ui.Painter, r ui.Rect) {
			a.paintGlass(p, w, h)
		})
	}, w, h)
	tt.Frame()

	img := tt.Image()
	if img == nil {
		t.Fatal("no frame")
	}
	var lit, left, right, top, bottom int
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			rr, g, b, _ := img.At(x, y).RGBA()
			if rr+g+b > 3*3000 {
				lit++
			}
			if rr+g+b <= 3*400 {
				continue
			}
			// Pixels in the glass band, well outside the tube.
			switch {
			case x < 8:
				left++
			case x > w-9:
				right++
			case y < 6:
				top++
			case y > h-7:
				bottom++
			}
		}
	}
	t.Logf("lit=%d of %d; band left=%d right=%d top=%d bottom=%d", lit, w*h, left, right, top, bottom)
	if lit < w*h/20 {
		t.Fatalf("only %d of %d lit: the composite lost the picture", lit, w*h)
	}
	if left < 60 || right < 60 || top < 60 || bottom < 60 {
		t.Fatalf("the reflection misses a side: left=%d right=%d top=%d bottom=%d", left, right, top, bottom)
	}
	out := filepath.Join(os.TempDir(), "mbz_glass_full.png")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s", out)
}
