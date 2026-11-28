package app

// The Mega Bezel screen, taken pass by pass from the preset the folder holds:
//
//	shaders/guest/hsm-crt-guest-advanced.inc   pass 30, the tube
//	shaders/base/post-crt-prep.inc             pass 32, the tube's masks and vignette
//
// Everything the two passes do to a pixel is here, in their own order, with the
// values MBZ__2__ADV-GLASS__GDV.slangp and the parameters' defaults give them.
// The parts that draw a frame, a bezel image, a logo, a light or a tube photo are
// the ones the preset leaves off (HSM_TUBE_DIFFUSE_MODE = 0,
// HSM_TUBE_STATIC_REFLECTION_IMAGE_ON = 0), and the ones that need RetroArch's
// pass graph (AvgLumPass, the info cache) are values this shader knows already:
// the screen is the picture the app lays out, so its rect is passed, not cached.
//
// The screen's placement stays GameRoom's (PIC_SIZE, PAD_Y, INT_SCALE): MBZ's
// non-integer scale and screen position parameters only move the tube inside
// RetroArch's output, which this app does with its own layout.

const mbzScreenSrc = `package main

var PIC_SIZE float
var PAD_Y float
var INT_TOL float
var INT_SCALE float
var GAME_ASPECT float
var GAMMA_INPUT float
// GLASS = 1 keeps the mirrored picture outside the tube: post-crt-prep's
// no-reflect branch multiplies the tube's own mask in, and pass 38 needs the
// band to hold the folded screen for its reflection to have anything to blur.
var GLASS float

// MBZ__2__ADV-GLASS__GDV.slangp, and the defaults of the parameters it leaves out.
// Each is the value the .slangp's #define chain ends at, not the raw parameter.
//   HSM_CURVATURE_MODE 1 (2D), HSM_CRT_CURVATURE_SCALE 100 -> 1
//   HSM_CURVATURE_2D_SCALE_LONG_AXIS 100 -> 1, SHORT 100 -> 1
//   HSM_BZL_INNER_CURVATURE_SCALE 100 -> 1
//   HSM_GLOBAL_CORNER_RADIUS 10, HSM_BZL_INNER_CORNER_RADIUS_SCALE 100 -> 1
//   HSM_SCREEN_CORNER_RADIUS_SCALE 100 -> 1
//   HSM_TUBE_EMPTY_THICKNESS 0 -> 0, HSM_TUBE_BLACK_EDGE_THICKNESS -7 -> -0.049
//   HSM_SCREEN_REFLECTION_SCALE 100 -> 1, POS_X/Y 0
//   HSM_SCREEN_VIGNETTE_ON 1, STRENGTH 20 -> 40, POWER 4 -> 0.04
//   GAMMA_INPUT 2.4, scangamma 2.4, gamma_c 1, h_sharp 5.2, s_sharp 0.5
//   scanline1 6, scanline2 8, beam_min 1.3, beam_max 1, beam_size 0.6
//   scans 0.5 -> 1.5*0.5, scan_falloff 1, spike 1, gsl 0, ssharp 0, tds 0
//   HSM_CORE_RES_SAMPLING_MULT_OPPOSITE_DIR 100 -> 1 (hsm_intres 1)

func exp2c(x float) float { return pow(2.0, x) }

func signc(x float) float {
	if x > 0.0 {
		return 1.0
	}
	if x < 0.0 {
		return -1.0
	}
	return 0.0
}

func outsideSpace(c vec2) bool {
	return abs(c.x-0.5) > 0.501 || abs(c.y-0.5) > 0.501
}

// HSM_GetCrtPiCurvedCoord, with HSM_CURVATURE_MODE == 1: the radius is x²+y².
func crtPi(c vec2, curv vec2) vec2 {
	k := curv * 5.0
	bar := vec2(1.0, 1.0) - 0.23*k
	c2 := c - vec2(0.5, 0.5)
	rsq := c2.x*c2.x + c2.y*c2.y
	c2 = c2 + c2*(k*rsq)
	c2 = c2 * bar
	return c2 + vec2(0.5, 0.5)
}

// HSM_Get2DCurvedCoord: the barrel, rescaled so the screen's own edges stay put.
func curv2d(c vec2, curv vec2) vec2 {
	cc := crtPi(c, curv) - vec2(0.5, 0.5)
	re := crtPi(vec2(1.0, 0.5), curv) - vec2(0.5, 0.5)
	be := crtPi(vec2(0.5, 1.0), curv) - vec2(0.5, 0.5)
	out := vec2(cc.x*0.5/re.x, cc.y*0.5/be.y)
	return out + vec2(0.5, 0.5)
}

// HSM_GetCurvatureValues at 100% on both axes.
func curvatureValues(aspect float) vec2 {
	if aspect < 1.0 {
		return vec2(0.04, 0.03)
	}
	return vec2(0.03, 0.04)
}

// HSM_GetCurvedCoord for 2D curvature.
func curvedCoord(c vec2, mult float, aspect float) vec2 {
	return curv2d(c, mult*curvatureValues(aspect))
}

// HSM_GetMirrorWrappedCoord.
func mirrorWrap(c vec2) vec2 {
	o := c
	ctr := c - vec2(0.5, 0.5)
	if abs(ctr.x) > 0.5 || abs(ctr.y) > 0.5 {
		o = ctr + vec2(0.5, 0.5)
	}
	o = vec2(mod(o.x, 2.0), mod(o.y, 2.0))
	m := o - vec2(0.5, 0.5)
	mx := clamp(clamp(abs(m.x)-0.5, 0.0, 1.0)*100000.0, 0.0, 1.0)
	my := clamp(clamp(abs(m.y)-0.5, 0.0, 1.0)*100000.0, 0.0, 1.0)
	mx = mx * 2.0 * signc(m.x) * (abs(m.x) - 0.5)
	my = my * 2.0 * signc(m.y) * (abs(m.y) - 0.5)
	m = m - vec2(mx, my)
	return m + vec2(0.5, 0.5)
}

// HSM_GetCornerMask, verbatim: a rounded corner measured in the screen's own
// units, the radius and the sharpness the parameters give it.
func cornerMask(c vec2, aspect float, radius float, sharp float) float {
	nc := min(c, vec2(1.0, 1.0)-c) * vec2(aspect, 1.0)
	cd := max(radius/1000.0, (1.0-sharp)*0.01)
	nc = vec2(cd, cd) - min(nc, vec2(cd, cd))
	d := sqrt(dot(nc, nc))
	return clamp((cd-d)*(sharp*500.0+100.0), 0.0, 1.0)
}

// HSM_GetScreenVignetteFactor.
func screenVignette(c vec2) float {
	v := mirrorWrap(c)
	v = (v - vec2(0.5, 0.5)) / 1.01 + vec2(0.5, 0.5)
	v = v * (vec2(1.0, 1.0) - v)
	vig := v.x * v.y * 40.0
	return min(pow(vig, 0.04), 1.0)
}

// HSM_GetScreenScaleWithEdgeHeight: an edge thickness as a share of the screen
// height, grown around the screen.
func withEdge(scale vec2, t vec2, outAspect float) vec2 {
	aspect := scale.x / scale.y
	ex := 1.0 + (t.x/scale.y)/aspect/outAspect
	ey := 1.0 + t.y/scale.y
	return scale * vec2(ex, ey)
}

func stc(x float) float {
	return exp2c(-10.0*x*x)
}

func beam0(x float, color float, scanline float, c vec3) vec3 {
	tm := mix(1.3, 1.0, color)
	sat := mix(vec3(1.75, 1.75, 1.75), vec3(1.0, 1.0, 1.0), c)
	ex := x * tm
	ex = ex * ex
	return vec3(exp2c(-scanline*ex*sat.x), exp2c(-scanline*ex*sat.y), exp2c(-scanline*ex*sat.z))
}

// gc() from the CRT pass: the colour lifted by gamma_c about its own peak.
func gcv(c vec3) vec3 {
	mc := max(max(c.x, c.y), c.z)
	mg := pow(mc, 1.0/1.0)
	return c * (mg / (mc + 1e-10))
}

func sampleLin(at vec2, isz vec2) vec3 {
	p := vec2(at.x*isz.x, at.y*isz.y)
	c := image0Sample(p)
	return vec3(pow(c.x, GAMMA_INPUT), pow(c.y, GAMMA_INPUT), pow(c.z, GAMMA_INPUT))
}

func LayerEffect(pos vec2) vec4 {
	size := rectSize()
	ps := pixelScale()
	uv := pos / size

	isz := image0Size()
	ar := isz.x / isz.y
	if GAME_ASPECT > 0.4 {
		if GAME_ASPECT < 5.0 {
			ar = GAME_ASPECT
		}
	}
	padY := 1.0
	if PAD_Y > 0.0 {
		padY = 1.0 - PAD_Y*0.02
		if padY < 0.6 {
			padY = 0.6
		}
	}
	ratio := size.x / size.y
	rw := 1.0
	rh := 1.0
	if ratio > ar {
		rw = ar / ratio
		rh = 1.0
	} else {
		rw = 1.0
		rh = ratio / ar
	}
	rw = rw * PIC_SIZE * padY
	rh = rh * PIC_SIZE * padY
	if INT_SCALE > 0.5 {
		boxH := rh * size.y * ps
		boxW := rw * size.x * ps
		k := floor(boxH/isz.y*(1.0+INT_TOL))
		if m := floor(size.y * ps / isz.y); k > m {
			k = m
		}
		if m := floor(boxW / (isz.y * ar)); k > m {
			k = m
		}
		if k > 8.0 {
			k = 8.0
		}
		if k < 1.0 {
			k = 1.0
		}
		rh = k * isz.y / (size.y * ps)
		rw = k * isz.y * ar / (size.x * ps)
	}
	if rw < 0.03 {
		rw = 0.03
	}
	if rh < 0.03 {
		rh = 0.03
	}

	// The screen, in viewport units with y running up as MBZ's vTexCoord does.
	outAspect := size.x / size.y
	ss := vec2(rw, rh)
	sp := vec2((1.0-rw)*0.5, (1.0-rh)*0.5)
	screenAspect := ss.x * outAspect / ss.y
	v := vec2(uv.x, 1.0-uv.y)
	sc := (v - sp) / ss

	// TUBE_DIFFUSE (empty thickness 0) and TUBE (black edge -0.049).
	tds := ss
	tube := withEdge(tds, vec2(-0.049*1.2/100.0, -0.049), outAspect)
	tubeAspect := tube.x * outAspect / tube.y

	// HSM_GetCRTShaderCurvedCoord.
	cs := curvedCoord(sc, 1.0, screenAspect)
	if GLASS < 0.5 {
		if outsideSpace(cs) {
			rat := vec2(tube.x/ss.x, tube.y/ss.y)
			cs = (cs - vec2(0.5, 0.5)) / rat + vec2(0.5, 0.5)
		}
	}
	// HSM_GetCrtShaderFinalCoordExtraVariables with overscan 0 and no bloom.
	spos := mirrorWrap(cs)

	// The CRT pass's texel taps, with TATE 0 and hsm_intres 1.
	ps2 := vec2(1.0/isz.x, 1.0/isz.y)
	ogl := spos * isz - vec2(0.5, 0.5)
	fp := vec2(ogl.x-floor(ogl.x), ogl.y-floor(ogl.y))
	dx := vec2(ps2.x, 0.0)
	dy := vec2(0.0, ps2.y)
	pC4 := vec2(floor(ogl.x)*ps2.x, floor(ogl.y)*ps2.y) + vec2(0.5*ps2.x, 0.5*ps2.y)

	fpx := fp.x
	f := fp.y

	zero := exp2c(-5.2)
	sharp1 := 0.5 * zero
	fdiv := max(min(1.0, 2.0), 1.0)
	wl3 := (2.0 + fpx) / fdiv
	wl2 := (1.0 + fpx) / fdiv
	wl1 := fpx / fdiv
	wr1 := (1.0 - fpx) / fdiv
	wr2 := (2.0 - fpx) / fdiv
	wr3 := (3.0 - fpx) / fdiv
	wl3 = exp2c(-5.2*(wl3*wl3))
	wl2 = exp2c(-5.2*(wl2*wl2))
	wl1 = exp2c(-5.2*(wl1*wl1))
	wr1 = exp2c(-5.2*(wr1*wr1))
	wr2 = exp2c(-5.2*(wr2*wr2))
	wr3 = exp2c(-5.2*(wr3*wr3))
	fp1 := 1.0 - fpx
	twl3 := max(wl3-sharp1, 0.0)
	twl2 := max(wl2-sharp1, mix(-0.12, 0.0, 1.0-fp1*fp1))
	twl1 := max(wl1-sharp1, -0.12)
	twr1 := max(wr1-sharp1, -0.12)
	twr2 := max(wr2-sharp1, mix(-0.12, 0.0, 1.0-fpx*fpx))
	twr3 := max(wr3-sharp1, 0.0)

	l3 := sampleLin(pC4-off2(dx), isz)
	l2 := sampleLin(pC4-dx, isz)
	l1 := sampleLin(pC4, isz)
	r1 := sampleLin(pC4+dx, isz)
	r2 := sampleLin(pC4+off2(dx), isz)
	r3 := sampleLin(pC4+dx+off2(dx), isz)

	colmin := min(min(l1, r1), min(l2, r2))
	colmax := max(max(l1, r1), max(l2, r2))
	color1 := (l3*twl3 + l2*twl2 + l1*twl1 + r1*twr1 + r2*twr2 + r3*twr3) / (twl3+twl2+twl1+twr1+twr2+twr3)
	color1 = clamp(mix(clamp(color1, colmin, colmax), color1, 0.0), 0.0, 1.0)

	luma := vec3(0.2126, 0.7152, 0.0722)
	swl2 := max(twl2, 0.0) * (dot(l2, luma) + 0.025)
	swl1 := max(twl1, 0.0) * (dot(l1, luma) + 0.025)
	swr1 := max(twr1, 0.0) * (dot(r1, luma) + 0.025)
	swr2 := max(twr2, 0.0) * (dot(r2, luma) + 0.025)
	lm2 := max(max(l2.x, l2.y), l2.z)
	lm1 := max(max(l1.x, l1.y), l1.z)
	rm1 := max(max(r1.x, r1.y), r1.z)
	rm2 := max(max(r2.x, r2.y), r2.z)
	fsc1 := (lm2*swl2 + lm1*swl1 + rm1*swr1 + rm2*swr2) / (swl2+swl1+swr1+swr2)
	scolor1 := vec3(clamp(mix(max(max(color1.x, color1.y), color1.z), fsc1, 1.0), 0.0, 1.0))

	pC4 = pC4 + dy
	l3 = sampleLin(pC4-off2(dx), isz)
	l2 = sampleLin(pC4-dx, isz)
	l1 = sampleLin(pC4, isz)
	r1 = sampleLin(pC4+dx, isz)
	r2 = sampleLin(pC4+off2(dx), isz)
	r3 = sampleLin(pC4+dx+off2(dx), isz)
	colmin = min(min(l1, r1), min(l2, r2))
	colmax = max(max(l1, r1), max(l2, r2))
	color2 := (l3*twl3 + l2*twl2 + l1*twl1 + r1*twr1 + r2*twr2 + r3*twr3) / (twl3+twl2+twl1+twr1+twr2+twr3)
	color2 = clamp(mix(clamp(color2, colmin, colmax), color2, 0.0), 0.0, 1.0)
	lm2 = max(max(l2.x, l2.y), l2.z)
	lm1 = max(max(l1.x, l1.y), l1.z)
	rm1 = max(max(r1.x, r1.y), r1.z)
	rm2 = max(max(r2.x, r2.y), r2.z)
	swl2 = max(twl2, 0.0) * (dot(l2, luma) + 0.025)
	swl1 = max(twl1, 0.0) * (dot(l1, luma) + 0.025)
	swr1 = max(twr1, 0.0) * (dot(r1, luma) + 0.025)
	swr2 = max(twr2, 0.0) * (dot(r2, luma) + 0.025)
	fsc2 := (lm2*swl2 + lm1*swl1 + rm1*swr1 + rm2*swr2) / (swl2+swl1+swr1+swr2)
	scolor2 := vec3(clamp(mix(max(max(color2.x, color2.y), color2.z), fsc2, 1.0), 0.0, 1.0))

	// The two lines' beams, mixed at f.
	ssub := 0.0 * max(abs(scolor1.x-scolor2.x), abs(dot(color1, luma)-dot(color2, luma)))
	shape1 := mix(6.0, 8.0+ssub*scolor1.x*35.0, f)
	shape2 := mix(6.0, 8.0+ssub*scolor2.x*35.0, 1.0-f)
	wt1 := stc(f)
	wt2 := stc(1.0-f)
	sctmp := (scolor1*wt1 + scolor2*wt2) / (wt1+wt2)

	cref1 := mix(sctmp, scolor1, 0.6)
	creff1 := pow(max(max(cref1.x, cref1.y), cref1.z), 1.0)
	cref2 := mix(sctmp, scolor2, 0.6)
	creff2 := pow(max(max(cref2.x, cref2.y), cref2.z), 1.0)

	mc1 := max(max(color1.x, color1.y), color1.z) + 1e-10
	mc2 := max(max(color2.x, color2.y), color2.z) + 1e-10
	cref1 = color1 / mc1
	cref2 = color2 / mc2

	w1 := beam0(f, creff1, shape1, cref1)
	w2 := beam0(1.0-f, creff2, shape2, cref2)
	w3 := w1 + w2
	wf1 := max(max(w3.x, w3.y), w3.z)
	if wf1 > 1.0 {
		wf1 = 1.0 / wf1
		w1 = w1 * wf1
		w2 = w2 * wf1
	}

	color := min(gcv(color1)*w1 + gcv(color2)*w2, vec3(1.0, 1.0, 1.0))

	// post-crt-prep: the screen's corner, the tube's corner, and the black ring
	// between them, then the screen vignette. Tube images are off in this preset.
	// HSM_GetTubeCurvedCoord with apply_black_edge_offset 1: the tube is the
	// diffuse area pulled in by the black edge.
	tc := curvedCoord(sc, 1.0, screenAspect)
	edge := vec2(tube.x/tds.x, tube.y/tds.y)
	tc = (tc - vec2(0.5, 0.5)) / edge + vec2(0.5, 0.5)
	// tube_diffuse is the same coord before the black edge pulls it in.
	tdm := cornerMask(curvedCoord(sc, 1.0, screenAspect), tubeAspect, 10.0, 0.99)
	vig := screenVignette(mirrorWrap(tc))

	// This is post-crt-prep's IS_NO_REFLECT_PRESET branch: the tube's own mask,
	// with no glass band around it. The band and its blurred mirror are passes
	// 33-38, which are not in this shader yet.
	color = color * vig
	if GLASS < 0.5 {
		color = color * tdm
	}
	alpha := tdm
	if GLASS > 0.5 {
		alpha = 1.0
	}
	return vec4(color, alpha)
}

func off2(d vec2) vec2 {
	return d * 2.0
}
`
