package app

import "math"

// mbzRect is the screen's rectangle in Mega Bezel's own units: the screen's
// scale within the output, its centred offset, and the tube after its black
// edge pulls it in.
type mbzRect struct {
	ssx, ssy     float32
	spx, spy     float32
	tubex, tubey float32
	outAspect    float32
}

// mbzGeom computes mbzRect for a box of w×h DIPs painted at scale. The glass
// passes (34-38) and the CRT pass (30/32) all take these as uniforms, so a mask
// computed in pass 38 lands on the same pixels as the tube drawn in pass 30.
//
// The shape is this app's own — PIC_SIZE and PAD_Y decide how much of the window
// the picture fills, INT_SCALE rounds it to whole game pixels — while what Mega
// Bezel reads from its info cache is the result, not the recipe.
func mbzGeom(w, h, scale, iszW, iszH float32, gameAspect, picSize, padY, intScale, tol float32) mbzRect {
	ar := gameAspect
	if ar <= 0 && iszW > 0 && iszH > 0 {
		ar = iszW / iszH
	}
	if ar < 0.03 {
		ar = 1
	}
	pad := float32(1)
	if padY > 0 {
		pad = 1 - padY*0.02
		if pad < 0.6 {
			pad = 0.6
		}
	}
	ratio := w / h
	rw, rh := float32(1), float32(1)
	if ratio > ar {
		rw = ar / ratio
	} else {
		rh = ratio / ar
	}
	rw *= picSize * pad
	rh *= picSize * pad
	if intScale > 0.5 && iszH > 0 && w > 0 && h > 0 && scale > 0 {
		boxH := rh * h * scale
		boxW := rw * w * scale
		k := float32(math.Floor(float64((boxH / iszH) * (1 + tol))))
		if m := float32(math.Floor(float64(h * scale / iszH))); k > m {
			k = m
		}
		if m := float32(math.Floor(float64(boxW / (iszH * ar)))); k > m {
			k = m
		}
		if k > 8 {
			k = 8
		}
		if k < 1 {
			k = 1
		}
		rh = k * iszH / (h * scale)
		rw = k * iszH * ar / (w * scale)
	}
	if rw < 0.03 {
		rw = 0.03
	}
	if rh < 0.03 {
		rh = 0.03
	}
	outAspect := w / h
	return mbzRect{
		ssx: rw, ssy: rh,
		spx: (1 - rw) * 0.5, spy: (1 - rh) * 0.5,
		// HSM_GetScreenScaleWithEdgeHeight: the black edge is -0.049 of the
		// screen's height and -0.049*0.012 of its width.
		tubex: rw + (-0.049*1.2/100.0)/outAspect, tubey: rh + (-0.049),
		outAspect: outAspect,
	}
}
