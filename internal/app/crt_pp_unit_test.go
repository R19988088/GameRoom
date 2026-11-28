package app

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// TestPhosPPAlone runs PP-reflex with its two inputs made by copy passes: the
// window-sized picture and the 320x240 diffusion. It says whether the last pass,
// which carries the bezel, paints anything at all.
func TestPhosPPAlone(t *testing.T) {
	cp, err := shader.Compile(`package main

func LayerEffect(pos vec2) vec4 {
	uv := pos / rectSize()
	return image0Sample(uv)
}
`)
	if err != nil {
		t.Fatalf("%v", err)
	}
	pp, err := shader.Compile(crtV2Src)
	if err != nil {
		t.Fatalf("%v", err)
	}

	const pw, ph = 480, 270
	const dw, dh = 320, 240
	ppic := image.NewRGBA(image.Rect(0, 0, pw, ph))
	for y := 0; y < ph; y++ {
		for x := 0; x < pw; x++ {
			v := uint8(150 + (x%24)*3 + (y%16)*2)
			ppic.Set(x, y, color.RGBA{v, v, v, 255})
		}
	}
	pbmp := ui.NewBitmap(ppic)
	dbmp := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, dw, dh)))

	plc := ui.NewCanvas(pw, ph)
	dvc := ui.NewCanvas(dw, dh)
	blankP := blankBitmap(pw, ph)
	blankD := blankBitmap(dw, dh)

	ppU := map[string]any{
		"REFLECTION": 0.5, "E_OFFSET": 0.6, "B_CORNER": 0.5, "FILLET_D": -0.1,
		"PIC_SCALE_X": 0.9, "PIC_SCALE_Y": 0.9, "CORNER": 0.3, "CPOY": 0.0,
		"DIFFUSION": 0.33, "DIFF_OVEREXP": 0.0, "LINE_THICKNESS": 0.95,
		"MASK_INTENSITY": 0.7, "MASK_TYPE": 1.0, "INT_SCALE": 0.0,
		"VPX": 2.0, "VPY": 0.92, "VPZ": 0.9, "VPW": 0.9,
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Absolute().Left(0).Top(0).Width(pw).Height(ph).Draw(func(p *ui.Painter, r ui.Rect) {
			plc.Draw(p, func(ap *ui.Painter) {
				af := cp.Effect(shader.Options{Images: [4]*ui.Bitmap{pbmp}})
				af.PaintEffect(ap, ui.Rect{W: pw, H: ph}, blankP, ui.Point{})
			})
			dvc.Draw(p, func(dp *ui.Painter) {
				df := cp.Effect(shader.Options{Images: [4]*ui.Bitmap{dbmp}})
				df.PaintEffect(dp, ui.Rect{W: dw, H: dh}, blankD, ui.Point{})
			})
			pf := pp.Effect(shader.Options{
				Uniforms:        ppU,
				Images:          [4]*ui.Bitmap{plc.Bitmap(), dvc.Bitmap()},
				MaxSampleOffset: ui.Point{X: 48, Y: 48},
			})
			pf.PaintEffect(p, ui.Rect{W: pw, H: ph}, blankP, ui.Point{})
		})
	}, pw, ph)
	tt.Frame()
	tt.Frame()

	img := tt.Image()
	if img == nil {
		t.Fatal("no frame")
	}
	lo, hi, sum, n := 255, 0, 0, 0
	for y := 0; y < ph; y += 2 {
		for x := 0; x < pw; x += 2 {
			r, g, b, _ := img.At(x, y).RGBA()
			v := int((r + g + b) / 3 / 257)
			if v < lo {
				lo = v
			}
			if v > hi {
				hi = v
			}
			sum += v
			n++
		}
	}
	t.Logf("PP-reflex alone: mean %d, range %d..%d", sum/n, lo, hi)
}
