package app

import (
	"image"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// The glass chain as the app runs it: each pass draws into a canvas that the
// next pass reads, in the preset's own order and at the preset's own sizes.
//
//	window → 30/32 CRT+masks → 33 linearize 800×600 → 34 blur across →
//	35 blur down → 36 blur 128×128 → 37 blur 12×12 → 38 composite → window
//
// The sizes are the preset's: passes 33-35 are 800×600 (absolute), 36 is
// 128×128 and 37 is 12×12. Pass 38 runs at whatever the window is, because it
// is the one that has to land on screen pixels.

type mbzGlassChain struct {
	pw, ph int

	crt *ui.Canvas // 30/32, the tube and its masks
	lin *ui.Canvas // 33
	bh  *ui.Canvas // 34
	bv  *ui.Canvas // 35
	dif *ui.Canvas // 36
	glo *ui.Canvas // 37

	// PaintEffect lays an effect over the content bitmap's own size, so a pass
	// whose box is bigger than its input needs a carrier of the box's size.
	blank, blankBig, blank128, blank12 *ui.Bitmap

	lumaFor int
	luma    float32
}

type mbzGlassShaders struct {
	scr, linear, blur, blur9, comp *shader.Shader
}

// The standing light in the gap between the screen and the plate. Mega Bezel
// builds that line out of the reflection, so on a dark picture it has no
// highlight at all; this keeps a small one there whatever the picture is.
const mbzSeamGlow = 0.10

// reflection.inc: HSM_REFLECT_CORNER_FADE is global/100 (UI default 10) and
// HSM_REFLECT_CORNER_FADE_DISTANCE is global/100 (default 100). The preset sets
// CORNER_FADE to 0; the corner fold's reflection needs it, so the parameter's
// own default is used instead.
const (
	mbzCornerFade     = 0.10
	mbzCornerFadeDist = 1.0
	// HSM_REFLECT_DIRECT_AMOUNT (the default 150/100) is off: the mirror
	// reflection is the one switched off, the diffused reflection stays.
	mbzReflDirect   = 0.0
	mbzReflDiffused = 0.5
)

func blankBitmap(w, h int) *ui.Bitmap {
	return ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, w, h)))
}

// glassShaders compiles the chain once; a failure leaves a status line and takes
// the app back to its single-pass look.
func (a *App) glassShaders() *mbzGlassShaders {
	if a.mbzGlassShaders != nil {
		return a.mbzGlassShaders
	}
	s := &mbzGlassShaders{}
	var err error
	if s.scr, err = shader.Compile(mbzScreenSrc); err != nil {
		a.status = "滤镜无法编译：" + err.Error()
		return nil
	}
	if s.linear, err = shader.Compile(mbzLinearSrc); err != nil {
		a.status = "滤镜无法编译：" + err.Error()
		return nil
	}
	if s.blur, err = shader.Compile(mbzBlurSrc); err != nil {
		a.status = "滤镜无法编译：" + err.Error()
		return nil
	}
	if s.blur9, err = shader.Compile(mbzBlur9Src); err != nil {
		a.status = "滤镜无法编译：" + err.Error()
		return nil
	}
	if s.comp, err = shader.Compile(mbzGlassSrc); err != nil {
		a.status = "滤镜无法编译：" + err.Error()
		return nil
	}
	a.mbzGlassShaders = s
	return s
}

// glassChain returns the canvases for a window of pw×ph pixels, rebuilding them
// when the window's size changes.
func (a *App) glassChain(pw, ph int) *mbzGlassChain {
	if a.mbzGlass != nil && a.mbzGlass.pw == pw && a.mbzGlass.ph == ph {
		return a.mbzGlass
	}
	ch := &mbzGlassChain{pw: pw, ph: ph}
	ch.crt = ui.NewCanvas(pw, ph)
	ch.lin = ui.NewCanvas(800, 600)
	ch.bh = ui.NewCanvas(800, 600)
	ch.bv = ui.NewCanvas(800, 600)
	ch.dif = ui.NewCanvas(128, 128)
	ch.glo = ui.NewCanvas(12, 12)
	ch.blank = blankBitmap(pw, ph)
	ch.blankBig = blankBitmap(800, 600)
	ch.blank128 = blankBitmap(128, 128)
	ch.blank12 = blankBitmap(12, 12)
	a.mbzGlass = ch
	return ch
}

// averageLuma is the picture's mean luminance, which pass 38 uses for the static
// part of the edge glow. Mega Bezel reads it from its own downsampled pass; here
// the picture is already in hand.
func (ch *mbzGlassChain) averageLuma(img *image.RGBA, frames int) float32 {
	if ch.lumaFor == frames && frames != 0 {
		return ch.luma
	}
	if img == nil {
		return ch.luma
	}
	b := img.Bounds()
	n := b.Dx() * b.Dy()
	if n <= 0 {
		return ch.luma
	}
	var sum float64
	for y := b.Min.Y; y < b.Max.Y; y++ {
		row := img.Pix[y*img.Stride:]
		for x := b.Min.X; x < b.Max.X; x++ {
			sum += 0.2126*float64(row[x*4]) + 0.7152*float64(row[x*4+1]) + 0.0722*float64(row[x*4+2])
		}
	}
	ch.luma = float32(sum / float64(n) / 255.0)
	ch.lumaFor = frames
	return ch.luma
}

// paintGlass draws the whole glass: the six canvases, in order, then pass 38
// over the window's own pixels. The caller decides by glassReady whether the
// chain runs at all; a chain that cannot compile never gets here.
func (a *App) paintGlass(p *ui.Painter, w, h float32) {
	if a.gameBmp == nil {
		return
	}
	s := p.Scale()
	if s <= 0 {
		s = 1
	}
	pw := int(float32(w)*s + 0.5)
	ph := int(float32(h)*s + 0.5)
	if pw < 4 || ph < 4 {
		return
	}
	sh := a.glassShaders()
	if sh == nil {
		a.mbzGlassFail = true
		return
	}
	ch := a.glassChain(pw, ph)

	iszW, iszH := ui.ImageSize(a.gameBmp)
	g := mbzGeom(w, h, s, iszW, iszH, a.pictureRatio(),
		float32(a.value("PIC_SIZE")), float32(a.value("PAD_Y")),
		float32(a.value("INT_SCALE")), float32(a.value("INT_TOL")))

	// Every pass that needs the screen's rectangle gets the same numbers.
	geom := map[string]any{
		"SSX": g.ssx, "SSY": g.ssy, "SPX": g.spx, "SPY": g.spy,
		"TUBEX": g.tubex, "TUBEY": g.tubey, "OUTA": g.outAspect,
	}

	scrU := map[string]any{"GAMMA_INPUT": float32(2.4), "GLASS": float32(1)}
	for k, v := range geom {
		scrU[k] = v
	}
	scrFx := sh.scr.Effect(shader.Options{
		Uniforms:        scrU,
		Images:          [4]*ui.Bitmap{a.gameBmp},
		MaxSampleOffset: ui.Point{X: 1, Y: 1},
	})

	// Pass 33: DEFAULT_SRGB_GAMMA (2.2) over DEFAULT_CRT_GAMMA (2.4) minus 0.05.
	linFx := sh.linear.Effect(shader.Options{
		Uniforms: map[string]any{"GAMMA_P33": float32(1.0 / (2.2/2.4 - 0.05))},
		Images:   [4]*ui.Bitmap{ch.crt.Bitmap()},
	})

	hU := map[string]any{"DIRX": float32(1.0 / 800), "DIRY": float32(0)}
	vU := map[string]any{"DIRX": float32(0), "DIRY": float32(1.0 / 600)}
	for k, v := range geom {
		hU[k] = v
		vU[k] = v
	}
	hFx := sh.blur.Effect(shader.Options{Uniforms: hU, Images: [4]*ui.Bitmap{ch.lin.Bitmap(), ch.lin.Bitmap()}})
	vFx := sh.blur.Effect(shader.Options{Uniforms: vU, Images: [4]*ui.Bitmap{ch.bh.Bitmap(), ch.lin.Bitmap()}})

	// blur9_std_dev, the default the preset's blur9 passes run with.
	const sigma = 1.7533203125
	dFx := sh.blur9.Effect(shader.Options{
		Uniforms: map[string]any{"SIGMA": float32(sigma), "DX": float32(1.0 / 128), "DY": float32(1.0 / 128)},
		Images:   [4]*ui.Bitmap{ch.bv.Bitmap()},
	})
	gFx := sh.blur9.Effect(shader.Options{
		Uniforms: map[string]any{"SIGMA": float32(sigma), "DX": float32(1.0 / 12), "DY": float32(1.0 / 12)},
		Images:   [4]*ui.Bitmap{ch.bv.Bitmap()},
	})

	compU := map[string]any{"AVGLUM": ch.averageLuma(a.gameImg, a.gameFrames), "SEAM": float32(mbzSeamGlow),
		"REFLCORNERFADE": float32(mbzCornerFade), "REFLCORNERFADEDIST": float32(mbzCornerFadeDist),
		"REFLDIRECT": float32(mbzReflDirect), "REFLDIFFUSED": float32(mbzReflDiffused)}
	for k, v := range geom {
		compU[k] = v
	}
	compFx := sh.comp.Effect(shader.Options{
		Uniforms: compU,
		Images:   [4]*ui.Bitmap{ch.bv.Bitmap(), ch.dif.Bitmap(), ch.glo.Bitmap()},
	})

	ch.crt.Draw(p, func(cp *ui.Painter) {
		scrFx.PaintEffect(cp, ui.Rect{W: float32(pw), H: float32(ph)}, ch.blank, ui.Point{})
	})
	ch.lin.Draw(p, func(cp *ui.Painter) {
		linFx.PaintEffect(cp, ui.Rect{W: 800, H: 600}, ch.blankBig, ui.Point{})
	})
	ch.bh.Draw(p, func(cp *ui.Painter) {
		hFx.PaintEffect(cp, ui.Rect{W: 800, H: 600}, ch.blankBig, ui.Point{})
	})
	ch.bv.Draw(p, func(cp *ui.Painter) {
		vFx.PaintEffect(cp, ui.Rect{W: 800, H: 600}, ch.blankBig, ui.Point{})
	})
	ch.dif.Draw(p, func(cp *ui.Painter) {
		dFx.PaintEffect(cp, ui.Rect{W: 128, H: 128}, ch.blank128, ui.Point{})
	})
	ch.glo.Draw(p, func(cp *ui.Painter) {
		gFx.PaintEffect(cp, ui.Rect{W: 12, H: 12}, ch.blank12, ui.Point{})
	})
	compFx.PaintEffect(p, ui.Rect{W: w, H: h}, ch.crt.Bitmap(), ui.Point{})
}

// glassReady is whether the chain, rather than the single pass, should run.
func (a *App) glassReady() bool {
	return !a.mbzGlassFail && a.cfg.FilterPreset == "mbz" && a.cfg.FilterLevel != "off" && a.gameBmp != nil
}

