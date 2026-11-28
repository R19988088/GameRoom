package app

// The whole 脑浆油条 v2.0 chain, as its preset runs it: color-adjust at the core's
// size, phosphor-line at the window's, diffusion-h and diffusion-v at the preset's
// 320×240, and PP-reflex over them, which is the pass that carries the bezel.
//
// This is the five passes F00_PhosphorLineReflex(Base).slangp names, in that
// order, with the scales it names.

import (
	"math"
	"os"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

type crtV2Shaders struct {
	ca, pl, dh, dv, pp *shader.Shader
}

type crtV2Chain struct {
	pw, ph     int
	iszW, iszH int

	ca *ui.Canvas // pass 0, at the core's size
	pl *ui.Canvas // pass 1, at the window's
	dh *ui.Canvas // pass 2, 320×240
	dv *ui.Canvas // pass 3, 320×240

	blankCA *ui.Bitmap
	blankPL *ui.Bitmap
	blankD  *ui.Bitmap
}

// diffusionW, diffusionH are the preset's absolute sizes for diffusion-h.
const (
	diffusionW = 320
	diffusionH = 240
)

func (a *App) crtV2Shaders5() *crtV2Shaders {
	if a.v2ChainShaders != nil {
		return a.v2ChainShaders
	}
	s := &crtV2Shaders{}
	var err error
	if s.ca, err = shader.Compile(crtCASrc); err != nil {
		a.status = "滤镜无法编译：" + err.Error()
		a.v2ChainFail = true
		return nil
	}
	if s.pl, err = shader.Compile(crtPlSrc); err != nil {
		a.status = "滤镜无法编译：" + err.Error()
		a.v2ChainFail = true
		return nil
	}
	if s.dh, err = shader.Compile(crtDhSrc); err != nil {
		a.status = "滤镜无法编译：" + err.Error()
		a.v2ChainFail = true
		return nil
	}
	if s.dv, err = shader.Compile(crtDvSrc); err != nil {
		a.status = "滤镜无法编译：" + err.Error()
		a.v2ChainFail = true
		return nil
	}
	if s.pp, err = shader.Compile(crtV2Src); err != nil {
		a.status = "滤镜无法编译：" + err.Error()
		a.v2ChainFail = true
		return nil
	}
	a.v2ChainShaders = s
	return s
}

func (a *App) crtV2Chain(pw, ph, iszW, iszH int) *crtV2Chain {
	if a.v2Chain != nil && a.v2Chain.pw == pw && a.v2Chain.ph == ph &&
		a.v2Chain.iszW == iszW && a.v2Chain.iszH == iszH {
		return a.v2Chain
	}
	ch := &crtV2Chain{pw: pw, ph: ph, iszW: iszW, iszH: iszH}
	ch.ca = ui.NewCanvas(iszW, iszH)
	ch.pl = ui.NewCanvas(pw, ph)
	ch.dh = ui.NewCanvas(diffusionW, diffusionH)
	ch.dv = ui.NewCanvas(diffusionW, diffusionH)
	ch.blankCA = blankBitmap(iszW, iszH)
	ch.blankPL = blankBitmap(pw, ph)
	ch.blankD = blankBitmap(diffusionW, diffusionH)
	a.v2Chain = ch
	return ch
}

// phosV2Ready is whether the five-pass chain, rather than the single pass, should
// draw this frame.
func (a *App) phosV2Ready() bool {
	//Off by default: the five-pass chain still renders an empty frame, while the
	//single-pass PP-reflex path (crtV2Src) is verified. Set GAMEROOM_PHOS_CHAIN=1
	//to drive the chain while that is being worked out.
	if os.Getenv("GAMEROOM_PHOS_CHAIN") != "1" {
		return false
	}

	return !a.v2ChainFail && a.cfg.FilterPreset == "phos2" && a.cfg.FilterLevel != "off" && a.gameBmp != nil
}

// paintPhosV2 runs the chain and lays its last pass over the window.
func (a *App) paintPhosV2(p *ui.Painter, w, h float32) {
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
	sh := a.crtV2Shaders5()
	if sh == nil {
		a.v2ChainFail = true
		return
	}
	iszF, iszFH := ui.ImageSize(a.gameBmp)
	iszW := int(iszF)
	iszH := int(iszFH)
	if iszW < 2 || iszH < 2 {
		return
	}
	ch := a.crtV2Chain(pw, ph, iszW, iszH)

	picScaleX := float64(a.value("PIC_SCALE_X"))
	picScaleY := float64(a.value("PIC_SCALE_Y"))
	if picScaleX == 0 {
		picScaleX = 1
	}
	if picScaleY == 0 {
		picScaleY = 1
	}
	curveX := float64(a.value("CURVE_X"))
	curveY := float64(a.value("CURVE_Y"))

	// --- pass 0: color-adjust, at the core's size -----------------------------
	caU := map[string]any{
		"NTSCintensity": float64(a.value("NTSCintensity")),
		"BLK":           float64(a.value("BLK")),
		"EXPOSURE":      float64(a.value("EXPOSURE")),
		"CT":            float64(a.value("CT")),
		"CORNER":        float64(a.value("CORNER")),
		"CPOY":          float64(a.value("CPOY")),
		"PPOY":          float64(a.value("PPOY")),
		"CAK":           float64(pw) / float64(ph),
		"CAW":           1.0 / float64(iszW),
		"CAH":           float64(iszH),
		"CASW":          1.0 / float64(iszH),
	}
	caFx := sh.ca.Effect(shader.Options{
		Uniforms:        caU,
		Images:          [4]*ui.Bitmap{a.gameBmp},
		MaxSampleOffset: ui.Point{X: 1, Y: 1},
	})
	if os.Getenv("PHOSV2_SHOW") == "ca" {
		// Straight onto the frame, no canvas, to tell a dead canvas from a dead pass.
		caFx.PaintEffect(p, ui.Rect{W: w, H: h}, ch.blankPL, ui.Point{})
		return
	}
	if os.Getenv("PHOSV2_SHOW") == "cacv" {
		ch.ca.Draw(p, func(cp *ui.Painter) {
			caFx.PaintEffect(cp, ui.Rect{W: float32(iszW), H: float32(iszH)}, ch.blankCA, ui.Point{})
		})
		p.Image(ch.ca.Bitmap(), ui.Rect{W: w, H: h}, ui.FillBox)
		return
	}

	// --- pass 1: phosphor-line, at the window's size --------------------------
	// vParameter and vParameter2 by phosphor-line's own vertex formulas.
	pv := float64(ph) / float64(iszH)
	q := pv * picScaleY
	tol := float64(a.value("INT_TOL"))
	intScale := float64(a.value("INT_SCALE"))
	hh := 0.0
	if q <= 4.0 {
		hh = 1.0
	}
	p2x := math.Max(math.Floor(q*(1.0+tol*hh)), 1.0)
	p1y := pv / p2x
	p1x := 1.0 / picScaleX
	if intScale > 0.75 {
		p1x = pv / p2x
	}
	p1z := (1.0 - 1.0/p1x) * 0.5
	p1w := (1.0 - 1.0/p1y) * 0.5
	p1w = math.Floor(p1w*float64(ph)) / float64(pw)
	p2z := math.Max(math.Floor(p2x*float64(a.value("LINE_PITCH_COEF"))+0.5), 3.0)
	delta := []float64{0.21, 0.15, 0.13, 0.12, 0.1}
	pd := delta[int(math.Min(p2z, 7.0))-3]

	plU := map[string]any{
		"GAMMA":           float64(a.value("GAMMA")),
		"LINE_PITCH_COEF": float64(a.value("LINE_PITCH_COEF")),
		"LINE_THICKNESS":  float64(a.value("LINE_THICKNESS")),
		"LINE_OPACITY":    float64(a.value("LINE_OPACITY")),
		"LINEAR":          float64(a.value("LINEAR")),
		"PIC_SCALE_X":     picScaleX,
		"PIC_SCALE_Y":     picScaleY,
		"INT_TOL":         tol,
		"INT_SCALE":       intScale,
		"CURVE_X":         curveX,
		"CURVE_Y":         curveY,
		"P1X":             p1x,
		"P1Y":             p1y,
		"P1Z":             p1z,
		"P1W":             p1w,
		"P2X":             p2x,
		"P2Z":             p2z,
		"P2W":             0.0,
		"PD":              pd,
	}
	plFx := sh.pl.Effect(shader.Options{
		Uniforms:        plU,
		Images:          [4]*ui.Bitmap{ch.ca.Bitmap()},
		MaxSampleOffset: ui.Point{X: 48, Y: 48},
	})

	// --- pass 2: diffusion-h, at 320×240 --------------------------------------
	dhU := map[string]any{
		"GAMMA": float64(a.value("GAMMA")),
		"DHG":   1.6 * float64(ph) / (float64(diffusionW) * float64(pw)),
	}
	dhFx := sh.dh.Effect(shader.Options{
		Uniforms:        dhU,
		Images:          [4]*ui.Bitmap{ch.ca.Bitmap()},
		MaxSampleOffset: ui.Point{X: 8, Y: 8},
	})

	// --- pass 3: diffusion-v, at 320×240 --------------------------------------
	dvU := map[string]any{"DVE": 1.6 / float64(diffusionW)}
	dvFx := sh.dv.Effect(shader.Options{
		Uniforms:        dvU,
		Images:          [4]*ui.Bitmap{ch.dh.Bitmap()},
		MaxSampleOffset: ui.Point{X: 8, Y: 8},
	})

	// --- pass 4: PP-reflex, over the window, from pass 1 and pass 3 ------------
	ppU := map[string]any{}
	for _, k := range knobs {
		ppU[uniformName(k.key)] = float64(a.value(k.key))
	}
	ppU["B_CORNER"] = float64(a.value("B_CORNER"))
	ppU["FILLET_D"] = float64(a.value("FILLET_D"))
	ppU["PIC_SCALE_X"] = picScaleX
	ppU["PIC_SCALE_Y"] = picScaleY
	ppU["CPOY"] = float64(a.value("CPOY"))
	// vParameter, by PP-reflex's own vertex formulas.
	ff := float64(ph) / float64(iszH)
	gg := ff * picScaleY
	hh2 := 0.0
	if gg <= 4.0 {
		hh2 = 1.0
	}
	ii := math.Max(math.Floor(gg*(1.0+tol*hh2)), 1.0)
	jj := ii / ff
	ll := jj - 1.0
	if !(ll > 0.0 && ll < tol*hh2) {
		ll = 0.0
	}
	kk := jj - ll
	ppU["VPY"] = kk / picScaleY
	asl := math.Max(ii, gg)
	ssp := float64(a.value("ss"))
	vpx := math.Floor(asl*0.6*ssp + 0.5)
	if asl < 3.0 {
		vpx = math.Ceil(asl * ssp)
	}
	if vpx < 2.0 {
		vpx = 2.0
	}
	ppU["VPX"] = vpx
	ppU["VPW"] = picScaleY * (1.0 + ll)
	if intScale > 0.25 {
		ppU["VPW"] = jj
	}
	ppU["VPZ"] = picScaleX
	if intScale > 0.75 {
		ppU["VPZ"] = ppU["VPW"]
	}
	ppFx := sh.pp.Effect(shader.Options{
		Uniforms:        ppU,
		Images:          [4]*ui.Bitmap{ch.pl.Bitmap(), ch.dv.Bitmap()},
		MaxSampleOffset: ui.Point{X: 48, Y: 48},
	})

	ch.ca.Draw(p, func(cp *ui.Painter) {
		caFx.PaintEffect(cp, ui.Rect{W: float32(iszW), H: float32(iszH)}, ch.blankCA, ui.Point{})
	})
	if dbg := os.Getenv("PHOSV2_SHOW"); dbg == "pl" || dbg == "dh" || dbg == "dv" {
		box := ui.Rect{W: w, H: h}
		switch dbg {
		case "pl":
			ch.pl.Draw(p, func(cp *ui.Painter) {
				plFx.PaintEffect(cp, ui.Rect{W: float32(pw), H: float32(ph)}, ch.blankPL, ui.Point{})
			})
			p.Image(ch.pl.Bitmap(), box, ui.FillBox)
		case "dh":
			ch.dh.Draw(p, func(cp *ui.Painter) {
				dhFx.PaintEffect(cp, ui.Rect{W: diffusionW, H: diffusionH}, ch.blankD, ui.Point{})
			})
			p.Image(ch.dh.Bitmap(), box, ui.FillBox)
		case "dv":
			ch.dh.Draw(p, func(cp *ui.Painter) {
				dhFx.PaintEffect(cp, ui.Rect{W: diffusionW, H: diffusionH}, ch.blankD, ui.Point{})
			})
			ch.dv.Draw(p, func(cp *ui.Painter) {
				dvFx.PaintEffect(cp, ui.Rect{W: diffusionW, H: diffusionH}, ch.blankD, ui.Point{})
			})
			p.Image(ch.dv.Bitmap(), box, ui.FillBox)
		}
		return
	}
	ch.pl.Draw(p, func(cp *ui.Painter) {
		plFx.PaintEffect(cp, ui.Rect{W: float32(pw), H: float32(ph)}, ch.blankPL, ui.Point{})
	})
	ch.dh.Draw(p, func(cp *ui.Painter) {
		dhFx.PaintEffect(cp, ui.Rect{W: diffusionW, H: diffusionH}, ch.blankD, ui.Point{})
	})
	ch.dv.Draw(p, func(cp *ui.Painter) {
		dvFx.PaintEffect(cp, ui.Rect{W: diffusionW, H: diffusionH}, ch.blankD, ui.Point{})
	})
	ppFx.PaintEffect(p, ui.Rect{W: w, H: h}, ch.pl.Bitmap(), ui.Point{})

	// PHOSV2_SHOW=ca|pl|dh|dv shows one pass instead of the frame, so a black
	// frame can be traced to the pass that produced it.
	if dbg := os.Getenv("PHOSV2_SHOW"); dbg != "" {
		box := ui.Rect{W: w, H: h}
		switch dbg {
		case "ca":
			p.Image(ch.ca.Bitmap(), box, ui.FillBox)
		case "pl":
			p.Image(ch.pl.Bitmap(), box, ui.FillBox)
		case "dh":
			p.Image(ch.dh.Bitmap(), box, ui.FillBox)
		case "dv":
			p.Image(ch.dv.Bitmap(), box, ui.FillBox)
		}
	}
}
