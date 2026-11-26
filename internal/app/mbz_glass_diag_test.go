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

// A diagnostic: each glass pass lands in its own PNG, so a wrong frame can be
// traced to the pass that made it instead of guessed at from the last one.
func TestMBZGlassDiag(t *testing.T) {
	const w, h = 160, 90
	const pw, ph = 200, 150
	src := image.NewRGBA(image.Rect(0, 0, 320, 224))
	for y := 0; y < 224; y++ {
		for x := 0; x < 320; x++ {
			src.Set(x, y, color.RGBA{uint8(40 + x%200), uint8(40 + y%180), 220, 255})
		}
	}
	bmp := ui.NewBitmap(src)

	shScr, _ := shader.Compile(mbzScreenSrc)
	shLin, _ := shader.Compile(mbzLinearSrc)
	shBl, _ := shader.Compile(mbzBlurSrc)

	crt := ui.NewCanvas(w, h)
	lin := ui.NewCanvas(pw, ph)
	bh := ui.NewCanvas(pw, ph)
	bv := ui.NewCanvas(pw, ph)

	ar := 320.0 / 224.0
	outA := float64(w) / float64(h)
	rw, rh := 0.5*ar/outA, 0.5
	spx, spy := (1-rw)/2, (1-rh)/2
	tx, ty := -0.049*1.2/100, -0.049
	tubex := rw * (1 + (tx/rh)/(rw/rh)/outA)
	tubey := rh * (1 + ty/rh)

	scrFx := shScr.Effect(shader.Options{
		Uniforms: map[string]any{
			"PIC_SIZE": float32(0.5), "PAD_Y": float32(0), "INT_SCALE": float32(0),
			"INT_TOL": float32(0.05), "GAMMA_INPUT": float32(2.4), "GAME_ASPECT": float32(ar),
		},
		Images:          [4]*ui.Bitmap{bmp},
		MaxSampleOffset: ui.Point{X: 1, Y: 1},
	})
	blurU := func(dx, dy float64) map[string]any {
		return map[string]any{
			"SSX": float32(rw), "SSY": float32(rh), "SPX": float32(spx), "SPY": float32(spy),
			"TUBEX": float32(tubex), "TUBEY": float32(tubey), "OUTA": float32(outA),
			"NUM": float32(12), "DIRX": float32(dx), "DIRY": float32(dy),
		}
	}
	linFx := shLin.Effect(shader.Options{Images: [4]*ui.Bitmap{crt.Bitmap()}})
	hFx := shBl.Effect(shader.Options{Uniforms: blurU(1.0/pw, 0), Images: [4]*ui.Bitmap{lin.Bitmap(), lin.Bitmap()}})
	vFx := shBl.Effect(shader.Options{Uniforms: blurU(0, 1.0/ph), Images: [4]*ui.Bitmap{bh.Bitmap(), lin.Bitmap()}})

	shots := map[string]*ui.Bitmap{}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(w, h).Draw(func(p *ui.Painter, r ui.Rect) {
			crt.Draw(p, func(cp *ui.Painter) {
				scrFx.PaintEffect(cp, ui.Rect{W: w, H: h}, bmp, ui.Point{})
			})
			lin.Draw(p, func(cp *ui.Painter) {
				linFx.PaintEffect(cp, ui.Rect{W: pw, H: ph}, crt.Bitmap(), ui.Point{})
			})
			bh.Draw(p, func(cp *ui.Painter) {
				hFx.PaintEffect(cp, ui.Rect{W: pw, H: ph}, lin.Bitmap(), ui.Point{})
			})
			bv.Draw(p, func(cp *ui.Painter) {
				vFx.PaintEffect(cp, ui.Rect{W: pw, H: ph}, bh.Bitmap(), ui.Point{})
			})
			p.Image(bv.Bitmap(), ui.Rect{X: 0, Y: 0, W: w, H: h}, ui.FillBox)
		})
	}, w, h)
	tt.Frame()
	_ = shots

	if img := tt.Image(); img != nil {
		var sx, sy, n int
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				if r+g+b > 3*6000 {
					sx += x
					sy += y
					n++
				}
			}
		}
		if n > 0 {
			t.Logf("lit=%d centroid=(%.1f,%.1f) window=(%d,%d)", n, float64(sx)/float64(n), float64(sy)/float64(n), w, h)
			if n < w*h/10 {
				t.Fatalf("only %d of %d lit: the chain lost the picture", n, w*h)
			}
			if cy := float64(sy) / float64(n); cy < h*0.15 || cy > h*0.85 {
				t.Fatalf("the picture is off the window: centroid y %.1f of %d", cy, h)
			}
		} else {
			t.Logf("nothing lit")
		}
		writePNG(t, "mbz_diag_crt.png", img)
	}
}

func writePNG(t *testing.T, name string, img image.Image) {
	out := filepath.Join(os.TempDir(), name)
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
