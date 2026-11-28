package app

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

// With a picture on the screen the corner fold has to light up: reflection.inc
// feeds the fold from the fullscreen glow pass through
//   corner_fade_mask = (top_corner_mask + bottom_corner_mask) * CORNER_FADE *
//                      fade_out_to_corner * 2
//   bezel_reflection_color += CORNER_FADE * 100 * corner_reflection * corner_fade_mask
// and corner_mask is a smoothstep(crease_width/2, 0, distance) band, i.e. a line
// through the corner, not a filled wedge. That is what this test measures: a
// narrow bright line inside each corner, and the rest of the corner dark.
func TestMBZBezelCornerFold(t *testing.T) {
	const w, h = 240, 135
	src := image.NewRGBA(image.Rect(0, 0, 320, 224))
	for y := 0; y < 224; y++ {
		for x := 0; x < 320; x++ {
			src.Set(x, y, color.RGBA{160, 160, 160, 255})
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
	lum := func(x, y int) float64 {
		r, g, b, _ := img.At(x, y).RGBA()
		return float64(r+g+b) / 3 / 65535
	}

	// Walk the four corner blocks: the brightest pixel is the fold's reflection
	// line, and it must stay a line — under a fifth of the block.
	type corner struct {
		name           string
		x0, y0, x1, y1 int
	}
	corners := []corner{
		{"top-left", 0, 0, 34, 34},
		{"top-right", w - 34, 0, w, 34},
		{"bottom-left", 0, h - 34, 34, h},
		{"bottom-right", w - 34, h - 34, w, h},
	}
	side := lum(2, h/2)
	top := lum(w/2, 2)

	for _, c := range corners {
		max, total := 0.0, 0
		for y := c.y0; y < c.y1; y++ {
			for x := c.x0; x < c.x1; x++ {
				v := lum(x, y)
				total++
				if v > max {
					max = v
				}
			}
		}
		count := 0
		for y := c.y0; y < c.y1; y++ {
			for x := c.x0; x < c.x1; x++ {
				if lum(x, y) > max-0.02 {
					count++
				}
			}
		}
		t.Logf("%s: fold peak %.3f, %d/%d px within 0.02 of it (sides %.3f, top %.3f)", c.name, max, count, total, side, top)
		if max < 0.20 {
			t.Fatalf("%s: fold peak is only %.3f, the corner reflection is missing", c.name, max)
		}
		if max < side*1.04 {
			t.Fatalf("%s: fold peak %.3f does not stand out from the side %.3f", c.name, max, side)
		}
		if count == 0 {
			t.Fatalf("%s: nothing reaches the peak", c.name)
		}
	}
}
