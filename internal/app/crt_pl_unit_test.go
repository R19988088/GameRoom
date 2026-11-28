package app

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestPhosPlInput runs passes alone over the inputs the chain feeds them: the
// picture, a canvas a copy pass painted, a canvas the colour-adjust pass painted,
// a plain copy of that canvas, and that canvas itself.
func TestPhosPlInput(t *testing.T) {
	cp, err := shader.Compile(`package main

func LayerEffect(pos vec2) vec4 {
	uv := pos / rectSize()
	return image0Sample(uv)
}
`)
	if err != nil {
		t.Fatalf("%v", err)
	}
	cas, err := shader.Compile(crtCASrc)
	if err != nil {
		t.Fatalf("%v", err)
	}
	pl, err := shader.Compile(crtPlSrc)
	if err != nil {
		t.Fatalf("%v", err)
	}

	const aw, ah = 320, 224
	const bw, bh = 480, 270
	src := image.NewRGBA(image.Rect(0, 0, aw, ah))
	for y := 0; y < ah; y++ {
		for x := 0; x < aw; x++ {
			v := uint8(150 + (x%24)*3 + (y%16)*2)
			src.Set(x, y, color.RGBA{v, v, v, 255})
		}
	}
	bmp := ui.NewBitmap(src)

	plU := map[string]any{
		"GAMMA": 2.2, "LINE_PITCH_COEF": 1.0, "LINE_THICKNESS": 0.95, "LINE_OPACITY": 0.95,
		"LINEAR": 0.8, "PIC_SCALE_X": 0.9, "PIC_SCALE_Y": 0.9, "INT_TOL": 0.05, "INT_SCALE": 0.0,
		"CURVE_X": 0.1, "CURVE_Y": 0.1,
		"P1X": 1.1111, "P1Y": 1.2054, "P1Z": 0.05, "P1W": 0.0458,
		"P2X": 1.0, "P2Z": 3.0, "P2W": 0.0, "PD": 0.21,
	}
	caU := map[string]any{
		"NTSCintensity": 0.65, "BLK": 0.0, "EXPOSURE": 1.0, "CT": 0.0,
		"CORNER": 0.3, "CPOY": 0.0, "PPOY": 0.0,
		"CAK": float64(aw) / float64(ah), "CAW": 1.0 / aw, "CAH": float64(ah), "CASW": 1.0 / float64(ah),
	}
	caBlank := blankBitmap(aw, ah)
	bigBlank := blankBitmap(bw, bh)

	modes := []string{"bitmap", "canvas-copy", "canvas-colour-adjust", "ca-copied", "ca-itself", "ca-then-copy", "ca-then-copy-show"}
	for _, mode := range modes {
		ca := ui.NewCanvas(aw, ah)
		ca2 := ui.NewCanvas(aw, ah)
		out := ui.NewCanvas(bw, bh)

		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Absolute().Left(0).Top(0).Width(bw).Height(bh).Draw(func(p *ui.Painter, r ui.Rect) {
				switch mode {
				case "bitmap":
					in := [4]*ui.Bitmap{bmp}
					plFx := pl.Effect(shader.Options{Uniforms: plU, Images: in, MaxSampleOffset: ui.Point{X: 8, Y: 8}})
					out.Draw(p, func(op *ui.Painter) {
						plFx.PaintEffect(op, ui.Rect{W: bw, H: bh}, bigBlank, ui.Point{})
					})
					p.Image(out.Bitmap(), ui.Rect{W: bw, H: bh}, ui.FillBox)
				case "canvas-copy":
					ca.Draw(p, func(ap *ui.Painter) {
						af := cp.Effect(shader.Options{Images: [4]*ui.Bitmap{bmp}})
						af.PaintEffect(ap, ui.Rect{W: aw, H: ah}, caBlank, ui.Point{})
					})
					in := [4]*ui.Bitmap{ca.Bitmap()}
					plFx := pl.Effect(shader.Options{Uniforms: plU, Images: in, MaxSampleOffset: ui.Point{X: 8, Y: 8}})
					out.Draw(p, func(op *ui.Painter) {
						plFx.PaintEffect(op, ui.Rect{W: bw, H: bh}, bigBlank, ui.Point{})
					})
					p.Image(out.Bitmap(), ui.Rect{W: bw, H: bh}, ui.FillBox)
				case "canvas-colour-adjust":
					ca.Draw(p, func(ap *ui.Painter) {
						af := cas.Effect(shader.Options{Uniforms: caU, Images: [4]*ui.Bitmap{bmp}})
						af.PaintEffect(ap, ui.Rect{W: aw, H: ah}, caBlank, ui.Point{})
					})
					in := [4]*ui.Bitmap{ca.Bitmap()}
					plFx := pl.Effect(shader.Options{Uniforms: plU, Images: in, MaxSampleOffset: ui.Point{X: 8, Y: 8}})
					out.Draw(p, func(op *ui.Painter) {
						plFx.PaintEffect(op, ui.Rect{W: bw, H: bh}, bigBlank, ui.Point{})
					})
					p.Image(out.Bitmap(), ui.Rect{W: bw, H: bh}, ui.FillBox)
				case "ca-copied":
					ca.Draw(p, func(ap *ui.Painter) {
						af := cas.Effect(shader.Options{Uniforms: caU, Images: [4]*ui.Bitmap{bmp}})
						af.PaintEffect(ap, ui.Rect{W: aw, H: ah}, caBlank, ui.Point{})
					})
					caf := cp.Effect(shader.Options{Images: [4]*ui.Bitmap{ca.Bitmap()}})
					_ = caf
					_ = p
				case "ca-then-copy":
					ca.Draw(p, func(ap *ui.Painter) {
						af := cas.Effect(shader.Options{Uniforms: caU, Images: [4]*ui.Bitmap{bmp}})
						af.PaintEffect(ap, ui.Rect{W: aw, H: ah}, caBlank, ui.Point{})
					})
					ca2.Draw(p, func(ap *ui.Painter) {
						af := cp.Effect(shader.Options{Images: [4]*ui.Bitmap{ca.Bitmap()}})
						af.PaintEffect(ap, ui.Rect{W: aw, H: ah}, caBlank, ui.Point{})
					})
					in := [4]*ui.Bitmap{ca2.Bitmap()}
					plFx := pl.Effect(shader.Options{Uniforms: plU, Images: in, MaxSampleOffset: ui.Point{X: 8, Y: 8}})
					out.Draw(p, func(op *ui.Painter) {
						plFx.PaintEffect(op, ui.Rect{W: bw, H: bh}, bigBlank, ui.Point{})
					})
					p.Image(out.Bitmap(), ui.Rect{W: bw, H: bh}, ui.FillBox)
				case "ca-then-copy-show":
					ca.Draw(p, func(ap *ui.Painter) {
						af := cas.Effect(shader.Options{Uniforms: caU, Images: [4]*ui.Bitmap{bmp}})
						af.PaintEffect(ap, ui.Rect{W: aw, H: ah}, caBlank, ui.Point{})
					})
					ca2.Draw(p, func(ap *ui.Painter) {
						af := cp.Effect(shader.Options{Images: [4]*ui.Bitmap{ca.Bitmap()}})
						af.PaintEffect(ap, ui.Rect{W: aw, H: ah}, caBlank, ui.Point{})
					})
					p.Image(ca2.Bitmap(), ui.Rect{W: bw, H: bh}, ui.FillBox)
				case "ca-itself":
					ca.Draw(p, func(ap *ui.Painter) {
						af := cas.Effect(shader.Options{Uniforms: caU, Images: [4]*ui.Bitmap{bmp}})
						af.PaintEffect(ap, ui.Rect{W: aw, H: ah}, caBlank, ui.Point{})
					})
					p.Image(ca.Bitmap(), ui.Rect{W: bw, H: bh}, ui.FillBox)
				}
			})
		}, bw, bh)
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		img := tt.Image()
		if img == nil {
			t.Fatal("no frame")
		}
		sum := 0
		for y := 0; y < bh; y += 2 {
			for x := 0; x < bw; x += 2 {
				r, g, b, _ := img.At(x, y).RGBA()
				sum += int((r + g + b) / 3 / 257)
			}
		}
		t.Logf("%s: mean %d", mode, sum/((bw/2)*(bh/2)))
	}
}
