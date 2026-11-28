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

// The whole glass chain, pass by pass at the preset's own sizes:
// 30+32 (viewport) -> 33 (800×600) -> 34 h -> 35 v -> 36 128×128, 37 12×12 -> 38.
func TestMBZGlassChain(t *testing.T) {
	const w, h = 240, 135
	const pw, ph = 800, 600
	src := image.NewRGBA(image.Rect(0, 0, 320, 224))
	var luma float64
	for y := 0; y < 224; y++ {
		for x := 0; x < 320; x++ {
			c := color.RGBA{uint8(40 + x%200), uint8(40 + y%180), 220, 255}
			src.Set(x, y, c)
			luma += (0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)) / 255.0
		}
	}
	luma /= float64(320 * 224)

	shScr, err := shader.Compile(mbzScreenSrc)
	if err != nil {
		t.Fatalf("screen: %v", err)
	}
	shLin, err := shader.Compile(mbzLinearSrc)
	if err != nil {
		t.Fatalf("linear: %v", err)
	}
	shBl, err := shader.Compile(mbzBlurSrc)
	if err != nil {
		t.Fatalf("blur: %v", err)
	}
	shB9, err := shader.Compile(mbzBlur9Src)
	if err != nil {
		t.Fatalf("blur9: %v", err)
	}
	shFx, err := shader.Compile(mbzGlassSrc)
	if err != nil {
		t.Fatalf("reflect: %v", err)
	}

	bmp := ui.NewBitmap(src)
	crt := ui.NewCanvas(w, h)
	lin := ui.NewCanvas(pw, ph)
	bh := ui.NewCanvas(pw, ph)
	bv := ui.NewCanvas(pw, ph)
	dif := ui.NewCanvas(128, 128)
	glo := ui.NewCanvas(12, 12)

	ar := 320.0 / 224.0
	outA := float64(w) / float64(h)
	rw, rh := 0.5*ar/outA, 0.5
	spx, spy := (1-rw)/2, (1-rh)/2
	tubex := rw * (1 + (-0.049*1.2/100/rh)/(rw/rh)/outA)
	tubey := rh * (1 + (-0.049)/rh)

	scrFx := shScr.Effect(shader.Options{
		Uniforms: map[string]any{
			"PIC_SIZE": float32(0.5), "PAD_Y": float32(0), "INT_SCALE": float32(0),
			"INT_TOL": float32(0.05), "GAMMA_INPUT": float32(2.4), "GAME_ASPECT": float32(ar), "GLASS": float32(1),
		},
		Images:          [4]*ui.Bitmap{bmp},
		MaxSampleOffset: ui.Point{X: 1, Y: 1},
	})
	baseU := func(dx, dy float64) map[string]any {
		return map[string]any{
			"SSX": float32(rw), "SSY": float32(rh), "SPX": float32(spx), "SPY": float32(spy),
			"TUBEX": float32(tubex), "TUBEY": float32(tubey), "OUTA": float32(outA),
			"NUM": float32(12), "DIRX": float32(dx), "DIRY": float32(dy),
		}
	}
	linFx := shLin.Effect(shader.Options{Images: [4]*ui.Bitmap{crt.Bitmap()}})
	hFx := shBl.Effect(shader.Options{Uniforms: baseU(1.0/pw, 0), Images: [4]*ui.Bitmap{lin.Bitmap(), lin.Bitmap()}})
	vFx := shBl.Effect(shader.Options{Uniforms: baseU(0, 1.0/ph), Images: [4]*ui.Bitmap{bh.Bitmap(), lin.Bitmap()}})
	dFx := shB9.Effect(shader.Options{
		Uniforms: map[string]any{"DX": float32(1.0 / pw), "DY": float32(1.0 / ph), "SIG": float32(1.2259765625)},
		Images:   [4]*ui.Bitmap{bv.Bitmap()},
	})
	gFx := shB9.Effect(shader.Options{
		Uniforms: map[string]any{"DX": float32(1.0 / pw), "DY": float32(1.0 / ph), "SIG": float32(1.2259765625)},
		Images:   [4]*ui.Bitmap{bv.Bitmap()},
	})
	fxU := baseU(0, 0)
	fxU["AVGLUM"] = float32(luma)
	fx := shFx.Effect(shader.Options{
		Uniforms: fxU,
		Images:   [4]*ui.Bitmap{bv.Bitmap(), dif.Bitmap(), glo.Bitmap()},
	})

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
			dif.Draw(p, func(cp *ui.Painter) {
				dFx.PaintEffect(cp, ui.Rect{W: 128, H: 128}, bv.Bitmap(), ui.Point{})
			})
			glo.Draw(p, func(cp *ui.Painter) {
				gFx.PaintEffect(cp, ui.Rect{W: 12, H: 12}, bv.Bitmap(), ui.Point{})
			})
			fx.PaintEffect(p, ui.Rect{X: 0, Y: 0, W: w, H: h}, crt.Bitmap(), ui.Point{})
		})
	}, w, h)
	tt.Frame()

	img := tt.Image()
	if img == nil {
		t.Fatal("no frame")
	}
	var lit, band int
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			rr, g, b, _ := img.At(x, y).RGBA()
			if rr+g+b > 3*3000 {
				lit++
			}
			// a pixel in the glass band, well outside the tube
			if x < 6 || x > w-7 {
				if rr+g+b > 3*400 {
					band++
				}
			}
		}
	}
	t.Logf("lit=%d band=%d of %d", lit, band, w*h)
	if lit < w*h/20 {
		t.Fatalf("only %d of %d lit: the composite lost the picture", lit, w*h)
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
