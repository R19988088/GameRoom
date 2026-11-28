package app

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestCRTV2Corner measures the two things the v2 switch has to get right, instead
// of looking at them:
//   - no dark ring: a few pixels outside the picture's left edge the colour is the
//     picture's own edge carried out, as PP's Source sample does past the frame;
//   - the crease lands inside the picture's own rounded corner: the same numbers
//     are drawn with the classic block and with v2, and the pixels that differ are
//     counted per corner box. If the crease were still out in the glass, nothing
//     inside the corners would differ.
func TestCRTV2Corner(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 320, 224))
	for y := 0; y < 224; y++ {
		for x := 0; x < 320; x++ {
			v := uint8(150 + (x%24)*3 + (y%16)*2)
			src.Set(x, y, color.RGBA{v, v, v, 255})
		}
	}
	bmp := ui.NewBitmap(src)

	sh, err := shader.Compile(crtShaderSrc)
	if err != nil {
		t.Fatalf("%v", err)
	}
	par := defaultCRT()
	for k, v := range map[string]float32{
		"CORNER": 0.3, "REFLECTION": 0.5, "E_OFFSET": 0.6,
		"B_CORNER": 0.5, "FILLET_D": -0.1, "PIC_SCALE_X": 1, "PIC_SCALE_Y": 1,
		"PIC_SIZE": 0.91, "PAD_Y": 0, "INT_SCALE": 0, "INT_TOL": 0.05,
		"CURVE_X": 0, "CURVE_Y": 0, "DIFFUSION": 0, "GAMMA": 2.2,
	} {
		par[k] = v
	}

	const w, h = 480, 270
	render := func(preset string) *image.RGBA {
		a := &App{
			gameBmp:  bmp,
			fxShader: sh,
			cfg:      config{FilterLevel: "normal", FilterPreset: preset},
			crt:      par,
		}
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
		return img
	}
	img := render("phos2")
	img2 := render("phos")

	// The picture's box, as the shader lays it out for 4:3 in a 16:9 window.
	ar := 320.0 / 224.0
	ratio := float64(w) / float64(h)
	rh := 1.0
	rw := 1.0
	if ratio > ar {
		rw = ar / ratio
	} else {
		rh = ratio / ar
	}
	rw *= 0.91
	rh *= 0.91
	pw := rw * w
	ph := rh * h
	px0 := (w - pw) * 0.5
	py0 := (h - ph) * 0.5

	lum := func(im *image.RGBA, x, y int) int {
		r, g, b, _ := im.At(x, y).RGBA()
		return int((r + g + b) / 3 / 257)
	}

	// 1. The ring outside the picture: the edge carried out, not a black band.
	ring := 0
	for d := 1; d <= 6; d++ {
		ring += lum(img, int(px0)-d, h/2)
	}
	if ring/6 < 20 {
		t.Errorf("dark ring outside the picture: mean %d at 1..6 px left of it", ring/6)
	}

	// 2. The corner boxes: the corner radius the preset cuts, plus the offset PP
	// mirrors across, plus a few pixels to see the streak itself.
	kk := 0.3 * 0.1 * ph
	box := int(kk + 0.6*0.01*ph + 6)
	corners := [4][2]float64{
		{px0, py0}, {px0 + pw, py0}, {px0, py0 + ph}, {px0 + pw, py0 + ph},
	}
	diffCorner, diffOther, peak, diffIn := 0, 0, 0, 0
	var peakAt image.Point
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dv := lum(img, x, y) - lum(img2, x, y)
			if dv < 0 {
				dv = -dv
			}
			if dv < 10 {
				continue
			}
			diffIn++
			in := false
			for _, c := range corners {
				if math.Abs(float64(x)-c[0]) <= float64(box) && math.Abs(float64(y)-c[1]) <= float64(box) {
					in = true
				}
			}
			if in {
				diffCorner++
			} else {
				diffOther++
			}
			if dv > peak {
				peak, peakAt = dv, image.Point{x, y}
			}
		}
	}
	// 3. The corner's own profile: the crease reads as a bright run along the
	// diagonal of the notch, so the brightest pixel inside the corner box has to
	// beat the picture's own level there.
	flatIn := 0
	for d := 6; d <= 14; d++ {
		flatIn += lum(img, int(px0)+box+d, int(py0)+box+d)
	}
	flatIn /= 9
	best := 0
	var bestAt image.Point
	for y := int(py0); y <= int(py0)+box*2; y++ {
		for x := int(px0); x <= int(px0)+box*2; x++ {
			if x < 0 || y < 0 || x >= w || y >= h {
				continue
			}
			if l := lum(img, x, y); l > best {
				best, bestAt = l, image.Point{x, y}
			}
		}
	}
	t.Logf("picture %.0fx%.0f at %.0f,%.0f; corner box %d; ring %d; picture level near corner %d; corner peak %d at %v",
		pw, ph, px0, py0, box, ring/6, flatIn, best, bestAt)
	t.Logf("v2 vs classic: %d px differ (%d in the corner boxes, %d elsewhere), peak %d at %v",
		diffIn, diffCorner, diffOther, peak, peakAt)
	if diffCorner < 8 {
		t.Errorf("the crease did not land in the corners: only %d px differ there", diffCorner)
	}
	if best < flatIn+8 {
		t.Errorf("no crease brightness in the corner: peak %d against %d beside it", best, flatIn)
	}

	dir := os.Getenv("TEMP")
	if dir == "" {
		dir = "."
	}
	out := filepath.Join(dir, "crt_v2_corner.png")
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
