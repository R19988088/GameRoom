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

// The chain at a small window, one canvas per dump: every pass lands in its own
// PNG and its lit pixels are counted per band sector, so a frame that only
// lights one corner is a number, not an impression.
func TestMBZGlassDump(t *testing.T) {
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
	bmp := ui.NewBitmap(src)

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

	// The same numbers the app hands its passes (mbzGeom).
	g := mbzGeom(w, h, 1, 320, 224, 320.0/224.0, 0.5, 0, 0, 0.05)
	geom := func() map[string]any {
		return map[string]any{
			"SSX": g.ssx, "SSY": g.ssy, "SPX": g.spx, "SPY": g.spy,
			"TUBEX": g.tubex, "TUBEY": g.tubey, "OUTA": g.outAspect,
		}
	}

	scrU := geom()
	scrU["GAMMA_INPUT"] = float32(2.4)
	scrU["GLASS"] = float32(1)
	scrFx := shScr.Effect(shader.Options{
		Uniforms:        scrU,
		Images:          [4]*ui.Bitmap{bmp},
		MaxSampleOffset: ui.Point{X: 1, Y: 1},
	})

	linU := map[string]any{"GAMMA_P33": float32(1.0 / (2.2/2.4 - 0.05))}

	// Which canvas the frame shows: -1 the composite, else one pass's canvas.
	names := map[int]string{-1: "final", 1: "pass33", 2: "pass35", 4: "pass36", 5: "pass37"}
	for _, pick := range []int{-1, 1, 2, 4, 5} {
		crt := ui.NewCanvas(w, h)
		lin := ui.NewCanvas(pw, ph)
		bh := ui.NewCanvas(pw, ph)
		bv := ui.NewCanvas(pw, ph)
		dif := ui.NewCanvas(128, 128)
		glo := ui.NewCanvas(12, 12)
		// PaintEffect lays the effect over the content's own size: a pass whose
		// box is bigger than its input needs a carrier of the box's size.
		blankWin := blankBitmap(w, h)
		blankBig := blankBitmap(pw, ph)
		blank128 := blankBitmap(128, 128)
		blank12 := blankBitmap(12, 12)

		linFx := shLin.Effect(shader.Options{Uniforms: linU, Images: [4]*ui.Bitmap{crt.Bitmap()}})
		hU := geom()
		hU["DIRX"] = float32(1.0 / pw)
		hU["DIRY"] = float32(0)
		vU := geom()
		vU["DIRX"] = float32(0)
		vU["DIRY"] = float32(1.0 / ph)
		hFx := shBl.Effect(shader.Options{Uniforms: hU, Images: [4]*ui.Bitmap{lin.Bitmap(), lin.Bitmap()}})
		vFx := shBl.Effect(shader.Options{Uniforms: vU, Images: [4]*ui.Bitmap{bh.Bitmap(), lin.Bitmap()}})
		dFx := shB9.Effect(shader.Options{
			Uniforms: map[string]any{"DX": float32(1.0 / 128), "DY": float32(1.0 / 128), "SIGMA": float32(1.7533203125)},
			Images:   [4]*ui.Bitmap{bv.Bitmap()},
		})
		gFx := shB9.Effect(shader.Options{
			Uniforms: map[string]any{"DX": float32(1.0 / 12), "DY": float32(1.0 / 12), "SIGMA": float32(1.7533203125)},
			Images:   [4]*ui.Bitmap{bv.Bitmap()},
		})
		fxU := geom()
		fxU["AVGLUM"] = float32(luma)
		fx := shFx.Effect(shader.Options{
			Uniforms: fxU,
			Images:   [4]*ui.Bitmap{bv.Bitmap(), dif.Bitmap(), glo.Bitmap()},
		})

		pick := pick
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Size(w, h).Draw(func(p *ui.Painter, r ui.Rect) {
				crt.Draw(p, func(cp *ui.Painter) {
					scrFx.PaintEffect(cp, ui.Rect{W: w, H: h}, bmp, ui.Point{})
				})
				lin.Draw(p, func(cp *ui.Painter) {
					linFx.PaintEffect(cp, ui.Rect{W: pw, H: ph}, blankBig, ui.Point{})
				})
				bh.Draw(p, func(cp *ui.Painter) {
					hFx.PaintEffect(cp, ui.Rect{W: pw, H: ph}, blankBig, ui.Point{})
				})
				bv.Draw(p, func(cp *ui.Painter) {
					vFx.PaintEffect(cp, ui.Rect{W: pw, H: ph}, blankBig, ui.Point{})
				})
				dif.Draw(p, func(cp *ui.Painter) {
					dFx.PaintEffect(cp, ui.Rect{W: 128, H: 128}, blank128, ui.Point{})
				})
				glo.Draw(p, func(cp *ui.Painter) {
					gFx.PaintEffect(cp, ui.Rect{W: 12, H: 12}, blank12, ui.Point{})
				})
				switch pick {
				case -1:
					fx.PaintEffect(p, ui.Rect{X: 0, Y: 0, W: w, H: h}, crt.Bitmap(), ui.Point{})
				case 1:
					p.Image(lin.Bitmap(), ui.Rect{W: w, H: h}, ui.FillBox)
				case 2:
					p.Image(bv.Bitmap(), ui.Rect{W: w, H: h}, ui.FillBox)
				case 3:
					p.Image(crt.Bitmap(), ui.Rect{W: w, H: h}, ui.FillBox)
				case 4:
					p.Image(dif.Bitmap(), ui.Rect{W: w, H: h}, ui.FillBox)
				case 5:
					p.Image(glo.Bitmap(), ui.Rect{W: w, H: h}, ui.FillBox)
				}
				_ = blankWin
			})
		}, w, h)
		tt.Frame()
		if img := tt.Image(); img != nil {
			dumpBands(t, names[pick], img, w, h)
			writePNG(t, "mbz_dump_"+names[pick]+".png", img)
		}
	}
}

// dumpBands counts the lit pixels of each band sector: left, right, top,
// bottom and the total.
func dumpBands(t *testing.T, name string, img image.Image, w, h int) {
	var left, right, top, bottom, total int
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r+g+b <= 3*1200 {
				continue
			}
			total++
			fx, fy := float64(x)/float64(w), float64(y)/float64(h)
			switch {
			case fx < 0.1:
				left++
			case fx > 0.9:
				right++
			case fy < 0.1:
				top++
			case fy > 0.9:
				bottom++
			}
		}
	}
	t.Logf("%s %dx%d lit=%d left=%d right=%d top=%d bottom=%d", name, w, h, total, left, right, top, bottom)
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
