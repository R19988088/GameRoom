package app

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// Probe: each glass pass alone, at a small size, over a filled source.
func TestMBZPassProbe(t *testing.T) {
	const w, h = 160, 120
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(40 + x), uint8(40 + y), 200, 255})
		}
	}
	src := ui.NewBitmap(img)

	ident, err := shader.Compile(`package main

func LayerEffect(pos vec2) vec4 {
	return image0Sample(pos * image0Size())
}
`)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		src  string
		u    map[string]any
	}{
		{"linear33", mbzLinearSrc, map[string]any{"GAMMA_P33": float32(1.153846)}},
		{"blur34", mbzBlurSrc, map[string]any{
			"SSX": float32(0.5), "SSY": float32(0.5), "SPX": float32(0.25), "SPY": float32(0.25),
			"TUBEX": float32(0.451), "TUBEY": float32(0.451), "OUTA": float32(w) / float32(h),
			"DIRX": float32(1.0 / w), "DIRY": float32(0),
		}},
		{"blur9_36", mbzBlur9Src, map[string]any{"SIGMA": float32(1.7533203125), "DX": float32(1.0 / w), "DY": float32(1.0 / h)}},
	}
	for _, tc := range cases {
		sh, err := shader.Compile(tc.src)
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		// The source as a canvas that an earlier pass filled, the way the chain
		// feeds each pass.
		up := ui.NewCanvas(w, h)
		upFx := ident.Effect(shader.Options{Images: [4]*ui.Bitmap{src}})
		blankUp := blankBitmap(w, h)
		cv := ui.NewCanvas(w, h)
		fx := sh.Effect(shader.Options{Uniforms: tc.u, Images: [4]*ui.Bitmap{up.Bitmap(), up.Bitmap(), up.Bitmap()}})
		blank := blankBitmap(w, h)
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Size(w, h).Draw(func(p *ui.Painter, r ui.Rect) {
				up.Draw(p, func(cp *ui.Painter) {
					upFx.PaintEffect(cp, ui.Rect{W: w, H: h}, blankUp, ui.Point{})
				})
				cv.Draw(p, func(cp *ui.Painter) {
					fx.PaintEffect(cp, ui.Rect{W: w, H: h}, blank, ui.Point{})
				})
				p.Image(cv.Bitmap(), ui.Rect{W: w, H: h}, ui.FillBox)
			})
		}, w, h)
		tt.Frame()
		got := tt.Image()
		var lit int
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				r, g, b, _ := got.At(x, y).RGBA()
				if r+g+b > 3*1200 {
					lit++
				}
			}
		}
		t.Logf("%s: lit=%d center=%v corner=%v", tc.name, lit, got.At(w/2, h/2), got.At(1, 1))
		writePNG(t, "mbz_pass_"+tc.name+".png", got)
	}
}
