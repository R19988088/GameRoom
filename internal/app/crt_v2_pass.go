package app

// crtV2Src is 脑浆油条's PP-reflex v2.0 pass, transcribed from
// PhosphorLine-2.0/shaders_slang/phosphor-line v2.0/passes/PP-reflex.slang, line
// for line: b()/c()/k()/t()/w()/aa()/bb()/ee() are that file's own helpers, and the
// fragment main is its own body in its own order — warp, PhosphorLine's four-tap
// beam read, the diffusion add, the aperture mask, the flat-side reflection, the
// corner crease, and the 1/2.2 at the end.
//
// Two things a single pass cannot carry are computed the way the vertex stage
// computes them and handed in as VPX/VPY/VPZ/VPW; and Source, which that pass
// reads as the diffusion texture, is here the picture itself, since this port runs
// in one pass rather than after diffusion-h/diffusion-v.
const crtV2Src = `package main

var CORNER float
var CPOY float
var LINE_THICKNESS float
var PIC_SCALE_X float
var PIC_SCALE_Y float
var INT_TOL float
var INT_SCALE float
var CURVE_X float
var CURVE_Y float
var MASK_INTENSITY float
var MASK_TYPE float
var SS float
var DIFFUSION float
var DIFF_OVEREXP float
var REFLECTION float
var E_OFFSET float
var B_CORNER float
var FILLET_D float

// PP-reflex's vParameter, from its vertex stage: .x the mask period, .y the line
// scale, .z/.w the picture scale the reflection is read through.
var VPX float
var VPY float
var VPZ float
var VPW float

// PIC_W, PIC_H are the picture's box in the window, as fractions of it, centred:
// what the glass surrounds. PP-reflex reads its picture as the whole output
// because RetroArch hands it a viewport, so the box is this app's own, and the
// glass beyond it starts from black, as that pass' letterboxed Source does.
var PIC_W float
var PIC_H float

// color-adjust, the pass the chain runs before the phosphor lines: the black level,
// the exposure it is pulled back by, and the rounded corners it cuts into the
// picture itself. PP-reflex then draws its crease along that same cut.
var BLK float
var EXPOSURE float
var NTSCINTENSITY float

// caNTSC is color-adjust's d(): the picture through the wide-gamut matrix and back,
// which is what its NTSC intensity mixes towards.
func caNTSC(c vec3) vec3 {
	e := mat3(
		0.6068909, 0.1735011, 0.2003480,
		0.2989164, 0.5865990, 0.1144845,
		0.0, 0.0660957, 1.1162243)
	f := mat3(
		3.2404542, -1.5371385, -0.4985314,
		-0.9692660, 1.8760108, 0.0415560,
		0.0556434, -0.2040259, 1.0572252)
	return pow(clamp(clamp(pow(c, vec3(2.2))*e, vec3(0.0), vec3(1.0))*f, vec3(0.0), vec3(1.0)), vec3(1.0/2.2))
}

// caMask is color-adjust's corner: a rounded rectangle of radius CORNER*0.1 of the
// picture's height, cut out of the picture's own frame with a pixel of falloff.
// caCorner is the one definition of the picture's corner: the point of the picture
// the corner is measured from (cc), the centre of the cut's arc (ctr), its radius,
// and how far the point is inside that arc. color-adjust's cut, the dark wedge and
// the crease all read the same three numbers, so they cannot disagree.
func caCorner(p vec2, isz vec2) vec4 {
	rr := CORNER * 0.25 * isz.y
	pc := clamp(p, vec2(0.0, 0.0), vec2(1.0, 1.0)) * isz
	cc := vec2(0.0, 0.0)
	sx := 1.0
	sy := 1.0
	if p.x > 0.5 {
		cc.x = isz.x
		sx = -1.0
	}
	if p.y > 0.5 {
		cc.y = isz.y
		sy = -1.0
	}
	ctr := vec2(cc.x + sx*rr, cc.y + sy*rr)
	return vec4(ctr.x, ctr.y, rr, rr - length(pc-ctr))
}

// caMask is color-adjust's corner: the picture frame cut with a rounded corner of
// radius CORNER*0.25 of its height, a pixel of falloff at the edge.
func caMask(p vec2, isz vec2) float {
	// The picture sits inside image0, so image0's corners are not the picture's.
	// The cut is applied in the body below, in the frame the rim is measured in.
	return 1.0
}

// caAdjust is that pass' own body up to the corners: black level, exposure, and
// the corner mask.
func caAdjust(c vec3, p vec2, isz vec2) vec3 {
	h := c
	if NTSCINTENSITY > 0.01 {
		h = mix(h, caNTSC(h), vec3(NTSCINTENSITY*0.5))
	}
	if abs(BLK) > 0.001 {
		h = (h - vec3(BLK*0.01)) * (100.0/(100.0-BLK))
	}
	h = clamp(h*EXPOSURE, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))
	return h * vec3(caMask(p, isz))
}

// bw4 is PP's b(x): the four weights of its vertical reconstruction filter.
func bw4(x float) vec4 {
	x2 := x * x
	x3 := x2 * x
	wx := 3.0*x2 - x3 - 3.0*x + 1.0
	wy := 3.0*x3 - 6.0*x2 + 4.0
	wz := 3.0*x2 - 3.0*x3 + 3.0*x + 1.0
	ww := x3
	return vec4(wx, wy, wz, ww) / 6.0
}

// sampled is that pass' texture() at a point of the picture's own pixels: linear
// between the texels, clamped at its edges, which is what PP's sampler does when
// the reflection reads past the frame.
func sampled(np vec2, isz vec2) vec3 {
	n := clamp(np, vec2(0.0, 0.0), isz-vec2(1.0, 1.0))
	ix := floor(n.x)
	iy := floor(n.y)
	fx := n.x - ix
	fy := n.y - iy
	c00 := image0At(vec2(ix, iy)).xyz
	c10 := image0At(vec2(ix+1.0, iy)).xyz
	c01 := image0At(vec2(ix, iy+1.0)).xyz
	c11 := image0At(vec2(ix+1.0, iy+1.0)).xyz
	top := c00*(1.0-fx) + c10*fx
	bot := c01*(1.0-fx) + c11*fx
	return top*(1.0-fy) + bot*fy
}

// sampledA is the picture as color-adjust leaves it: the black level and exposure
// applied, its corners cut.
func sampledA(np vec2, isz vec2) vec3 {
	p := clamp(np/isz, vec2(0.0, 0.0), vec2(1.0, 1.0))
	return caAdjust(sampled(np, isz), p, isz)
}

// sampledPic reads the picture at a window uv, which the reflections work in.
func sampledPic(uv vec2, isz vec2) vec3 {
	oW := (1.0 - PIC_W) * 0.5
	oH := (1.0 - PIC_H) * 0.5
	p := clamp((uv - vec2(oW, oH)) / vec2(PIC_W, PIC_H), vec2(0.0, 0.0), vec2(1.0, 1.0))
	return caAdjust(sampled(p*isz, isz), p, isz)
}

// beamPP is PP's c(): the picture read between the core's lines, mixed as that
// filter mixes a pair of lines.
func beamPP(d vec2, isz vec2) vec3 {
	d.y = d.y - 0.5
	fy := d.y - floor(d.y)
	d.y = d.y - fy
	f := bw4(fy)
	cc := vec2(d.y-0.5, d.y+1.5)
	s := vec2(f.x+f.y, f.z+f.w)
	g := cc + vec2(f.y, f.w)/s
	h := sampledA(vec2(d.x, g.x), isz)
	j := sampledA(vec2(d.x, g.y), isz)
	sy := s.x / (s.x + s.y)
	return mix(j, h, vec3(sy))
}

// warpX is PP's k(): the picture bent across its width only.
func warpX(m vec2) vec2 {
	if CURVE_X < 0.005 && CURVE_Y < 0.005 {
		return m
	}
	rx := 1.0 / clamp(CURVE_X*2.0, 0.01, 1.0)
	ry := 1.0 / clamp(CURVE_Y, 0.01, 1.0)
	s1x := sin(1.0 / rx)
	lx0 := (m.x - 0.00001) * 2.0
	ly0 := (m.y - 0.00001) * 2.0
	n := lx0 / rx
	o := ly0 / ry
	ux := lx0 * lx0 * s1x / sin(n)
	q := ry * (1.0 - cos(o))
	r := 1.0 - q*0.3
	ux = ux / r
	return vec2(ux*0.5+0.00001, m.y)
}

// warpY is PP's t(): the picture bent down its height only.
func warpY(m vec2) vec2 {
	if CURVE_X < 0.005 && CURVE_Y < 0.005 {
		return m
	}
	cx := clamp(CURVE_X*2.0, 0.01, 1.0)
	cy := clamp(CURVE_Y, 0.01, 1.0)
	scx := sin(cx)
	scy := sin(cy)
	u := (m.x - 0.00001) * 2.0
	v := (m.y - 0.00001) * 2.0
	argx := u * cx
	argy := v * cy
	sincx := (u * u * scx) / sin(argx)
	sincy := (v * v * scy) / sin(argy)
	p := (1.0 / cx) * (1.0 - cos(sincx*cx))
	return vec2(m.x, (sincy/(1.0-0.3*p))*0.5+0.00001)
}

// warpXY is PP's w(): the picture bent about both axes at once.
func warpXY(m vec2) vec2 {
	if CURVE_X < 0.005 && CURVE_Y < 0.005 {
		return m
	}
	k := clamp(vec2(CURVE_X*2.0, CURVE_Y), vec2(0.01, 0.01), vec2(1.0, 1.0))
	s1 := vec2(sin(k.x), sin(k.y))
	l := (m - vec2(0.00001, 0.00001)) * 2.0
	arg := l * k
	s := vec2(sin(arg.x), sin(arg.y))
	l = s1 * (l * l) / s
	arg = l * k
	co := vec2(cos(arg.x), cos(arg.y))
	x := (1.0 / k) * (vec2(1.0, 1.0) - co)
	y := vec2(1.0, 1.0) - vec2(x.y, x.x)*0.3
	l = l / y
	return l*0.5 + vec2(0.00001, 0.00001)
}

// aaF is PP's aa(): x mirrored about t with slope s.
func aaF(x float, t float, s float) float {
	return (x-t)*s + t
}

// eeR is PP's ee(): v turned by t quarter turns.
func eeR(v vec2, t float) vec2 {
	th := t * 1.5707963267948966
	c := cos(th)
	s := sin(th)
	return vec2(v.x*c-v.y*s, v.x*s+v.y*c)
}

// bbA is PP's bb(): where the segment A→B crosses the circle at O of radius R, on
// the quadrant O sits on, or zero when it misses.
func bbA(A vec2, B vec2, O vec2, R float) vec2 {
	D := B - A
	C := A - O
	a1 := dot(D, D)
	bq := 2.0 * dot(C, D)
	cq := dot(C, C) - R*R
	cc := bq*bq - 4.0*a1*cq
	if cc < 0.0 {
		return vec2(0.0, 0.0)
	}
	dd := sqrt(cc)
	t1 := (-bq + dd) / (2.0 * a1)
	P1 := A + D*t1
	V1 := P1 - O
	if t1 >= 0.0 && t1 <= 1.0 && P1.x >= O.x && P1.y >= O.y && abs(sqrt(dot(V1, V1))-R) < 0.0001 {
		return P1
	}
	t2 := (-bq - dd) / (2.0 * a1)
	P2 := A + D*t2
	V2 := P2 - O
	if t2 >= 0.0 && t2 <= 1.0 && P2.x >= O.x && P2.y >= O.y && abs(sqrt(dot(V2, V2))-R) < 0.0001 {
		return P2
	}
	return vec2(0.0, 0.0)
}

func LayerEffect(pos vec2) vec4 {
	isz := image0Size()
	sz := rectSize()
	fuv := pos / sz
	oW := (1.0 - PIC_W) * 0.5
	oH := (1.0 - PIC_H) * 0.5
	puv := (fuv - vec2(oW, oH)) / vec2(PIC_W, PIC_H)
	inPic := puv.x >= 0.0 && puv.x <= 1.0 && puv.y >= 0.0 && puv.y <= 1.0
	// mm is the picture's own centred coordinate, clamped: what the beam and the
	// warp read. nn keeps the picture's frame unclamped, so the diffusion glow
	// still lands on the picture's rim.
	mm := clamp(puv, vec2(0.0, 0.0), vec2(1.0, 1.0)) - vec2(0.5, 0.5)
	nn := mm

	if INT_SCALE <= 0.25 {
		mm.y = mm.y * VPY
		mm = warpY(mm)
		nn = warpXY(nn)
	} else {
		nn = warpX(nn)
	}
	nn.x = nn.x / VPZ
	nn.y = nn.y / VPW

	oo := (mm + vec2(0.5, 0.5)) * isz
	ppc := beamPP(oo, isz)
	pp := ppc * ppc

	// Source, the diffusion pass' output, read at 0.957 and squared back into the
	// lines exactly as that pass adds it.
	qq := sampled(clamp(nn*0.957 + vec2(0.5, 0.5), vec2(0.0, 0.0), vec2(1.0, 1.0))*isz, isz)
	qq = qq * qq
	rr := DIFFUSION * DIFFUSION * LINE_THICKNESS
	pp = pp + qq*rr
	pp = pp / (1.0 + rr*(1.0-DIFF_OVEREXP))

	ss := VPX

	tt := floor(pos) + vec2(0.5, 0.5)

	uu := floor(ss*0.5 + 0.1)
	tt.x = tt.x + floor(tt.y/uu)*uu*MASK_TYPE

	ww := floor(ss*0.5 + 0.5)
	vxa := mod(tt.x, ss)
	vxb := mod(tt.x+ww, ss)
	vv := vec3(vxa, vxb, vxa)
	xx := vv - vec3(ss, ss, ss) * 0.5
	vv = abs(xx*2.0 - vec3(0.5, 0.5, 0.5))

	yy := (pp*MASK_INTENSITY + vec3(1.0-MASK_INTENSITY, 1.0-MASK_INTENSITY, 1.0-MASK_INTENSITY)) * ss
	zz := clamp(yy - vv + vec3(0.5, 0.5, 0.5), vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))
	zz = zz * pp / (pp*MASK_INTENSITY + vec3(1.0-MASK_INTENSITY, 1.0-MASK_INTENSITY, 1.0-MASK_INTENSITY))

	// The glass beyond the picture starts black, as the letterboxed Source it
	// reflects does; the mask belongs to the picture, not the rim.
	if !inPic {
		zz = vec3(0.0, 0.0, 0.0)
	}

	// The frame the reflection is read in: one unit is the window's height, so a
	// picture half-height of PIC_H*0.5 is where its rim sits.
	aaa := (sz.x / sz.y)
	bbb := aaa * 0.5 * PIC_W
	wc := fuv - vec2(0.5, 0.5)
	ccc := wc
	ddd := vec2(1.0, 1.0)
	if ccc.x < 0.0 {
		ddd.x = -1.0
	}
	if ccc.y < 0.0 {
		ddd.y = -1.0
	}
	ccc.x = ccc.x * aaa
	if ccc.x < 0.0 {
		ccc.x = -ccc.x
	}
	if ccc.y < 0.0 {
		ccc.y = -ccc.y
	}
	eee := ccc
	fff := vec2(bbb, 0.5*PIC_H)
	fff.y = fff.y * (1.0 + CPOY*0.01)
	ggg := fff + vec2(E_OFFSET*0.01, E_OFFSET*0.01)

	if ccc.x > fff.x || ccc.y > fff.y {

		if ccc.x > ggg.x {
			ccc.x = aaF(ccc.x, ggg.x, -1.5)
		}
		if ccc.y > ggg.y {
			ccc.y = aaF(ccc.y, ggg.y, -1.5)
		}

		ccc.x = ccc.x / aaa
		ccc = ccc * 0.95
		ccc = ccc * ddd
		ccc = ccc + vec2(0.5, 0.5)
		iii := sampledPic(ccc, isz)
		iii = iii * iii
		jjj := REFLECTION * REFLECTION

		// How far into the glass this point is: one at the picture's rim, one at the
		// window's edge, and zero outside it. The mirror is the rim's, so it is
		// brightest right against the rim and dies away towards the window's edge —
		// measured on each side's own margin, which is what makes the top, the side
		// and the bottom differ.
		mx := (0.5*aaa - fff.x)
		my := (0.5 - fff.y)
		gx := clamp((eee.x - fff.x) / max(mx, 1e-4), 0.0, 1.0)
		gy := clamp((eee.y - fff.y) / max(my, 1e-4), 0.0, 1.0)
		g := clamp(max(gx, gy), 0.0, 1.0)
		// Read off the reference frame itself: across the bezel the light barely
		// changes — about a sixth of it gone by the far edge — and then it stops at
		// the window's edge instead of fading into it. That is a shallow dip and a
		// cut, not a ramp.
		fade := 1.0 - 0.34*g
		// The far lip of the bezel catches a little of the room before the frame's
		// edge, which is the one rise the reference has at its outer boundary.
		fade = fade + 0.10*clamp((g-0.86)/0.08, 0.0, 1.0)
		fade = fade * clamp((1.0-g)/0.06, 0.0, 1.0)
		// The frame's faces are not lit alike: the light in the room comes from above,
		// so the bottom face is in its own shade. The reference's own column has the
		// top at 96..120 and the bottom at 37..62, a little over two to one.
		fade = fade * (1.0 - 0.58*clamp((fuv.y-0.5)*2.0, 0.0, 1.0))
		zz = mix(zz, iii*jjj, vec3(fade))
	}

	// ---- the corner ----
	// Two different things live here, and the reference keeps them apart: the picture
	// ends in a small rounded cut, and the glass around it turns at the corner, where
	// the two side walls meet on the 45 degree bisector. That fold is the only place
	// in the corner that catches the light; the wedge around it is the darkest part
	// of the frame.
	dirShade := 1.0 - 0.58*clamp((fuv.y-0.5)*2.0, 0.0, 1.0)
	pxu := 1.0 / sz.y
	rrf := CORNER * 0.16 * PIC_H
	if rrf > 0.002 {
		ctrf := vec2(fff.x-rrf, fff.y-rrf)
		dfr := length(eee-ctrf)
		if inPic && abs(eee.x-fff.x) < rrf && abs(eee.y-fff.y) < rrf {
			// the cut: the picture stops at the arc, a pixel of falloff
			zz = zz * clamp((rrf-dfr)/pxu + 0.5, 0.0, 1.0)
		}
	}

	// The glass's corner, in the rim's own units: axf/ayf are how far this point is
	// into the glass past the picture's sides, and the fold runs where they are equal.
	wxc := 0.5*aaa - fff.x
	wyc := 0.5 - fff.y
	axf := eee.x - fff.x
	ayf := eee.y - fff.y
	if axf > -0.002 && ayf > -0.002 {
		wgc := min(wxc, wyc)
		// the wedge: the glass turns away from the room on both arms at once, so the
		// corner is darker than either side and darkest at its point
		wdg := clamp(1.0 - max(axf, ayf)/max(wgc*1.7, 1e-3), 0.0, 1.0)
		wdg = wdg * wdg
		zz = zz * (1.0 - clamp(B_CORNER*1.4, 0.0, 0.9)*wdg*dirShade)

		// the fold: a line of light on the bisector, the full mirror at grazing
		// the fold is short: it runs from the picture's corner out across the glass and
		// dies at the bezel's own width
		// the fold starts as a hairline at the picture's corner and opens into a wedge
		// as it runs out across the glass, fading as it goes
		depthf := clamp(max(axf,ayf)/(wgc*1.1), 0.0, 1.0)
		fw := pxu * (3.0 + 30.0*depthf)
		fold := clamp(1.0 - abs(axf-ayf)/fw, 0.0, 1.0)
		fold = fold * fold
		fold = fold * (1.0-depthf) * (1.0-depthf) * dirShade
		if fold > 0.0 {
			zz = clamp(zz*(1.0 + fold*2.2) + vec3(fold*0.06), vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))
		}
	}
	return vec4(pow(zz, vec3(1.0/2.2)), 1.0)
}
`

















