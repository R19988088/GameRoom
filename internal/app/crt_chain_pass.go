package app

// The first four passes of 脑浆油条 v2.0's chain, transcribed from
// PhosphorLine-2.0/shaders_slang/phosphor-line v2.0/passes: color-adjust,
// phosphor-line, diffusion-h, diffusion-v. PP-reflex, the fifth, is crt_v2_pass.go.
//
// As in PP-reflex, what the slang files do in their vertex stage (the corner
// aspect, the line scale, the mask period, the pitch) is computed by the same
// formulas in Go and handed in as uniforms, because a Kage layer effect has the
// fragment stage only.

// crtCASrc is color-adjust.slang: the NTSC round trip, the black level and
// exposure, the temperature tint, and the rounded corner the picture is cut with.
const crtCASrc = `package main

var NTSCintensity float
var BLK float
var EXPOSURE float
var CT float
var CORNER float
var CPOY float
var PPOY float

// From color-adjust's vertex stage and UBO.
var CAK float  // FinalViewportSize.x * FinalViewportSize.w: the window's aspect
var CAW float  // OutputSize.w: 1 / this pass' width
var CAH float  // SourceSize.y: the input's height in pixels
var CASW float // SourceSize.w: 1 / the input's height

// caB is color-adjust's b(): the 6500K white point's matrix, column by column.
func caB(c float) vec3 {
	high := c > 6500.0
	c0 := vec3(0.0, -2902.1955373783176, -8257.7997278925690)
	c1 := vec3(0.0, 1669.5803561666639, 2575.2827530017594)
	c2 := vec3(1.0, 1.3302673723350029, 1.8993753891711275)
	if high {
		c0 = vec3(1745.0425298314172, 1216.6168361476490, -8257.7997278925690)
		c1 = vec3(-2666.3474220535695, -2173.1012343082230, 2575.2827530017594)
		c2 = vec3(0.55995389139931482, 0.70381203140554553, 1.8993753891711275)
	}
	v := vec3(c, c, c)
	raw := c0/(v+c1) + c2
	low := clamp(raw, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))
	var s float = 0.0
	if c < 1000.0 {
		s = 1.0 - c/1000.0
	}
	if s < 0.0 {
		s = 0.0
	}
	if s > 1.0 {
		s = 1.0
	}
	return mix(low, vec3(1.0, 1.0, 1.0), vec3(s))
}

// caD is color-adjust's d(): sRGB through the eye's response and back.
func caD(c vec3) vec3 {
	e0 := vec3(0.6068909, 0.1735011, 0.2003480)
	e1 := vec3(0.2989164, 0.5865990, 0.1144845)
	e2 := vec3(0.0000000, 0.0660957, 1.1162243)
	f0 := vec3(3.2404542, -1.5371385, -0.4985314)
	f1 := vec3(-0.9692660, 1.8760108, 0.0415560)
	f2 := vec3(0.0556434, -0.2040259, 1.0572252)
	l := pow(c, vec3(2.2, 2.2, 2.2))
	t := e0*l.x + e1*l.y + e2*l.z
	t = clamp(t, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))
	u := f0*t.x + f1*t.y + f2*t.z
	u = clamp(u, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))
	return pow(u, vec3(1.0/2.2, 1.0/2.2, 1.0/2.2))
}

func LayerEffect(pos vec2) vec4 {
	uv := pos / rectSize()
	g := uv
	g.y = g.y + PPOY*CASW
	col := image0Sample(g).rgb
	if NTSCintensity > 0.01 {
		col = mix(col, caD(col), vec3(NTSCintensity*0.5))
	}
	col = (col - vec3(BLK*0.01, BLK*0.01, BLK*0.01)) * (100.0/(100.0-BLK))
	col = clamp(col*EXPOSURE, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))
	out := col
	if abs(CT) > 0.01 {
		vc := caB(6500.0 + CT*1000.0)
		tint := col * vc
		lumH := dot(col, vec3(0.2126, 0.7152, 0.0722))
		lumI := dot(tint, vec3(0.2126, 0.7152, 0.0722))
		if lumI < 0.00001 {
			lumI = 0.00001
		}
		out = tint * (lumH / lumI)
	}
	if CORNER > 0.0 {
		jj := vec2(abs(uv.x-0.5)*CAK, abs(uv.y-0.5))
		l := CORNER * 0.1
		n := 1.0 + CPOY*0.01
		o := vec2(CAK*0.5, 0.5*n) - vec2(l, l)
		p := clamp((n*0.5-jj.y)*CAH*0.5+0.5, 0.0, 1.0)
		out = out * p
		if o.x <= jj.x && o.y <= jj.y {
			d := sqrt((jj.x-o.x)*(jj.x-o.x) + (jj.y-o.y)*(jj.y-o.y))
			r := (l + CAW*0.5 - d) / CAW
			out = out * clamp(r, 0.0, 1.0)
		}
	}
	return vec4(out.x, out.y, out.z, 1.0)
}
`

// crtPlSrc is phosphor-line.slang: the beam read of the picture, its photon's
// spread, the scanlines with their own cubic, and the aperture mask, at the
// window's own size.
const crtPlSrc = `package main

var GAMMA float
var LINE_PITCH_COEF float
var LINE_THICKNESS float
var LINE_OPACITY float
var LINEAR float
var PIC_SCALE_X float
var PIC_SCALE_Y float
var INT_TOL float
var INT_SCALE float
var CURVE_X float
var CURVE_Y float

// From phosphor-line's vertex stage.
var P1X float
var P1Y float
var P1Z float
var P1W float
var P2X float
var P2Z float
var P2W float
var PD float // delta[int(min(PITCH, 7.0)) - 3]

// plC is phosphor-line's c(): the colour's luminance, red-weighted.
func plC(col vec3) float {
	return col.x*0.3 + col.y*0.6 + col.z*0.1
}

// plD is phosphor-line's d(): the picture read between the core's lines, the
// squares mixed and then rooted.
func plD(uv vec2, e vec2) vec3 {
	ssz := image0Size()
	f := uv*ssz - vec2(0.5, 0.5)
	gx := f.x - floor(f.x)
	gy := f.y - floor(f.y)
	if e.x > 0.0001 {
		gx = clamp((gx-0.5)/e.x+0.5, 0.0, 1.0)
	} else {
		gx = 0.0
		if gx > 0.5 {
			gx = 1.0
		}
	}
	// e.y is the overscan test, which is 0 whenever the pass has no rows to spare:
	// the slang divides by it and lands on 0 or 1 through the clamp, so it is done
	// here as the step it works out to.
	if e.y > 0.0001 {
		gy = clamp((gy-0.5)/e.y+0.5, 0.0, 1.0)
	} else {
		gy = 0.0
		if gy > 0.5 {
			gy = 1.0
		}
	}
	p00 := floor(f) + vec2(0.5, 0.5)
	c00 := image0Sample(p00/ssz).rgb
	c10 := image0Sample((p00+vec2(1.0, 0.0))/ssz).rgb
	c01 := image0Sample((p00+vec2(0.0, 1.0))/ssz).rgb
	c11 := image0Sample((p00+vec2(1.0, 1.0))/ssz).rgb
	c00 = c00 * c00
	c10 = c10 * c10
	c01 = c01 * c01
	c11 = c11 * c11
	cx0 := mix(c00, c10, vec3(gx))
	cx1 := mix(c01, c11, vec3(gx))
	return sqrt(mix(cx0, cx1, vec3(gy)))
}

// plH is phosphor-line's h(): the width bent, about 0.50001 rather than 0.5.
func plH(r vec2) vec2 {
	if CURVE_X < 0.005 && CURVE_Y < 0.005 {
		return r
	}
	rx := 1.0 / clamp(CURVE_X*2.0, 0.01, 1.0)
	ry := 1.0 / clamp(CURVE_Y, 0.01, 1.0)
	s1x := sin(1.0 / rx)
	jx := (r.x - 0.50001) * 2.0
	jy := (r.y - 0.50001) * 2.0
	tx := jx / rx
	ty := jy / ry
	ux := jx * jx * s1x / sin(tx)
	qq := ry * (1.0 - cos(ty))
	m := 1.0 - qq*0.3
	ux = ux / m
	return vec2(ux*0.5+0.50001, r.y)
}

// plO is phosphor-line's o(): the scanline's own cubic, its second control point
// moved by d.
func plO(t vec3, d float) vec3 {
	t = clamp(t, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))
	u := vec3(1.0, 1.0, 1.0) - t
	tt := t * t
	uu := u * u
	uuu := uu * u
	ttt := tt * t
	y := uuu*0.0 + 3.0*uu*t*(0.25+d) + 3.0*u*tt*0.75 + ttt*1.0
	return clamp(y, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))
}

func LayerEffect(pos vec2) vec4 {
	sz := rectSize()
	ssz := image0Size()
	r := plH(pos / sz)
	r = r - vec2(P1Z, P1W)
	s := floor(r.y*sz.y) + 0.5
	r.x = r.x * P1X
	r.y = r.y * P1Y
	t := vec2(LINEAR, P2W)
	u := vec2(0.0, 0.0)
	// The edge: the colours on either side read across, so the picture keeps its
	// own edge instead of losing it to the gain.
	if ssz.x*1.0 > 1.5 {
		v := image0Sample(r - vec2(1.0/ssz.x*0.45, 0.0)).rgb
		w := image0Sample(r + vec2(1.0/ssz.x*0.45, 0.0)).rgb
		u.x = (plC(v) - plC(w)) * 0.25 / ssz.x
		u.x = u.x * LINEAR
		t.x = 1.0
	}
	y := plD(r-u, t)
	z := y
	yg := pow(y, vec3(GAMMA*0.5, GAMMA*0.5, GAMMA*0.5))
	if P2X*LINE_PITCH_COEF > 2.9 {
		zg := plO(z, PD)
		zg = pow(zg, vec3(GAMMA, GAMMA, GAMMA))
		a3 := (zg*0.7 + vec3(0.3, 0.3, 0.3)) * P2Z
		a3 = a3 * LINE_THICKNESS
		bb := mod(s, P2Z) - P2Z*0.5
		cr := abs(bb*2.0 - 0.5)
		cg := abs(-bb*2.0 - 0.5)
		ccc := vec3(cr, cg, cr)
		dd := clamp(a3-ccc+vec3(0.5, 0.5, 0.5), vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))
		dd = dd * zg / (zg*0.7 + vec3(0.3, 0.3, 0.3))
		dd = sqrt(dd)
		out := mix(yg, dd, vec3(LINE_OPACITY))
		return vec4(out.x, out.y, out.z, 1.0)
	}
	return vec4(yg.x, yg.y, yg.z, 1.0)
}
`

// crtDhSrc is diffusion-h.slang: the picture blurred across, in gamma light, at
// the preset's 320×240.
const crtDhSrc = `package main

var GAMMA float
var DHG float // OutputSize.z * FinalViewportSize.y * FinalViewportSize.z * 1.6

func dhB(v vec3) vec3 {
	return pow(v, vec3(GAMMA, GAMMA, GAMMA))
}

// dhC is diffusion-h's c(): the four texels around the point, in gamma light.
func dhC(uv vec2) vec3 {
	ssz := image0Size()
	d := uv*ssz - vec2(0.5, 0.5)
	ex := d.x - floor(d.x)
	ey := d.y - floor(d.y)
	p00 := floor(d) + vec2(0.5, 0.5)
	c00 := dhB(image0Sample(p00/ssz).rgb)
	c10 := dhB(image0Sample((p00+vec2(1.0, 0.0))/ssz).rgb)
	c01 := dhB(image0Sample((p00+vec2(0.0, 1.0))/ssz).rgb)
	c11 := dhB(image0Sample((p00+vec2(1.0, 1.0))/ssz).rgb)
	cx0 := mix(c00, c10, vec3(ex))
	cx1 := mix(c01, c11, vec3(ex))
	return mix(cx0, cx1, vec3(ey))
}

func LayerEffect(pos vec2) vec4 {
	uv := pos / rectSize()
	f := uv - vec2(0.5, 0.5)
	f = vec2(f.x*1.0527, f.y)
	g := DHG * (1.0 + dot(f, f)*0.5)
	ff := f + vec2(0.5, 0.5)
	h := dhC(ff) * 0.218663
	h = h + dhC(ff+vec2(g, 0.0)) * 0.188942
	h = h + dhC(ff-vec2(g, 0.0)) * 0.188942
	h = h + dhC(ff+vec2(2.0*g, 0.0)) * 0.121895
	h = h + dhC(ff-vec2(2.0*g, 0.0)) * 0.121895
	h = h + dhC(ff+vec2(3.0*g, 0.0)) * 0.058715
	h = h + dhC(ff-vec2(3.0*g, 0.0)) * 0.058715
	h = h + dhC(ff+vec2(4.0*g, 0.0)) * 0.021117
	h = h + dhC(ff-vec2(4.0*g, 0.0)) * 0.021117
	return vec4(sqrt(h).x, sqrt(h).y, sqrt(h).z, 1.0)
}
`

// crtDvSrc is diffusion-v.slang: the same down the picture, and the blue-grey
// tint it leaves at the end.
const crtDvSrc = `package main

var DVE float // SourceSize.z * 1.6

// dvA is diffusion-v's a(): the two lines around the point, squared and mixed.
func dvA(uv vec2) vec3 {
	ssz := image0Size()
	b := uv.y*ssz.y - 0.5
	c := b - floor(b)
	p0 := floor(b) + 0.5
	c0 := image0Sample(vec2(uv.x, p0/ssz.y)).rgb
	c1 := image0Sample(vec2(uv.x, (p0+1.0)/ssz.y)).rgb
	c0 = c0 * c0
	c1 = c1 * c1
	return mix(c0, c1, vec3(c))
}

func LayerEffect(pos vec2) vec4 {
	uv := pos / rectSize()
	d := uv - vec2(0.5, 0.5)
	d = vec2(d.x, d.y*1.0527)
	e := DVE * (1.0 + dot(d, d)*0.5)
	dd := d + vec2(0.5, 0.5)
	f := dvA(dd) * 0.218663
	f = f + dvA(dd+vec2(0.0, e)) * 0.188942
	f = f + dvA(dd-vec2(0.0, e)) * 0.188942
	f = f + dvA(dd+vec2(0.0, 2.0*e)) * 0.121895
	f = f + dvA(dd-vec2(0.0, 2.0*e)) * 0.121895
	f = f + dvA(dd+vec2(0.0, 3.0*e)) * 0.058715
	f = f + dvA(dd-vec2(0.0, 3.0*e)) * 0.058715
	f = f + dvA(dd+vec2(0.0, 4.0*e)) * 0.021117
	f = f + dvA(dd-vec2(0.0, 4.0*e)) * 0.021117
	out := sqrt(f*vec3(0.56, 0.71, 1.0))
	return vec4(out.x, out.y, out.z, 1.0)
}
`
