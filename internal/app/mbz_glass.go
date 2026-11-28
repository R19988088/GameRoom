package app

// Mega Bezel's glass chain, passes 33-35, transcribed from the preset's own
// numbers (MBZ__2__ADV-GLASS__GDV.slangp, with the defaults of the parameters it
// leaves out). Every constant below is the value Mega Bezel's parameter files
// compute for that preset; the comments name the source expression each line
// comes from, so a line can be checked against the .inc it was taken from.
//
// Pass 33  base/linearize-crt.inc: PostCRTPass at mip level 2, then gamma
//          2.2/2.4 - 0.05. RetroArch's textureLod(..., 2) is the 4x4 box that
//          defines mip 2, blended bilinearly between the four mip texels.
// Pass 34  base/blur-outside-screen.inc, horizontal, SourceSize.z step.
// Pass 35  the same, vertical, SourceSize.w step. Both keep BR_MirrorLowResPass
//          (pass 33) as the unblurred picture and blend by outside_ratio.

// mbzGlassCommon is shared by every glass pass: HSM's geometry helpers, copied
// expression for expression from common-functions.inc and helper-functions.inc.
const mbzGlassCommon = `package main

func signc(x float) float {
	if x < 0.0 {
		return -1.0
	}
	if x > 0.0 {
		return 1.0
	}
	return 0.0
}

// HHLP_QuadraticBezier(x, a): solve t for x, then return the curve's y at t.
func qb(x float, ax float, ay float) float {
	a := ax
	if a == 0.5 {
		a = a + 0.00001
	}
	om2a := 1.0 - 2.0*a
	t := (sqrt(a*a + om2a*x) - a) / om2a
	return (1.0-2.0*ay)*(t*t) + 2.0*ay*t
}

// HSM_Get2DCurvedCoord: HSM's 2D curvature, normalised so the screen's edge
// keeps touching the viewport's edge.
func crtPi(c vec2, curv vec2) vec2 {
	k := curv * 5.0
	bar := vec2(1.0, 1.0) - 0.23*k
	c2 := c - vec2(0.5, 0.5)
	rsq := c2.x*c2.x + c2.y*c2.y
	c2 = c2 + c2*(k*rsq)
	c2 = c2 * bar
	return c2 + vec2(0.5, 0.5)
}

func curvScale(aspect float) vec2 {
	if aspect < 1.0 {
		return vec2(0.04, 0.03)
	}
	return vec2(0.03, 0.04)
}

func curvedCoord(c vec2, mult float, aspect float) vec2 {
	curv := curvScale(aspect) * mult
	cc := crtPi(c, curv) - vec2(0.5, 0.5)
	re := crtPi(vec2(1.0, 0.5), curv) - vec2(0.5, 0.5)
	be := crtPi(vec2(0.5, 1.0), curv) - vec2(0.5, 0.5)
	return vec2(cc.x*0.5/re.x, cc.y*0.5/be.y) + vec2(0.5, 0.5)
}

// HSM_GetCornerMask: the rounded-rectangle mask whose two edge distances are
// compared against a corner radius and a sharpness-dependent cutoff.
func cornerMask(c vec2, aspect float, radius float, sharp float) float {
	nc := min(c, vec2(1.0, 1.0)-c) * vec2(aspect, 1.0)
	cd := max(radius/1000.0, (1.0-sharp)*0.01)
	nc = vec2(cd, cd) - min(nc, vec2(cd, cd))
	d := sqrt(dot(nc, nc))
	return clamp((cd-d)*(sharp*500.0+100.0), 0.0, 1.0)
}

func len2(v vec2) float {
	return sqrt(dot(v, v))
}

func norm2(v vec2) vec2 {
	l := sqrt(dot(v, v))
	if l < 0.0000001 {
		return v
	}
	return v / l
}

// HHLP_GetDistanceToLine(x1, y1, a, b, c)
func distLine(x1 float, y1 float, a float, b float, c float) float {
	return abs(a*x1+b*y1+c) / sqrt(a*a+b*b)
}

// HHLP_IsOutsideCoordSpace
func outsideSpace(c vec2) bool {
	if c.x < -0.001 || c.x > 1.001 || c.y < -0.001 || c.y > 1.001 {
		return true
	}
	return false
}

// withEdge grows the tube by its black edge, as HSM_GetScreenScaleWithEdgeHeight
// does: x scaled by the edge's share of the height, y by the edge itself.
func withEdge(td vec2, edge vec2, aspect float) vec2 {
	return vec2(td.x*(1.0+(edge.x/td.y)/(td.x/td.y)/aspect), td.y*(1.0+edge.y/td.y))
}
`

// Pass 33, linearize-crt.inc:
//
//	FragColor = mix(textureLod(CRTPass, uv, 2), textureLod(PostCRTPass, uv, 2),
//	                HSM_REFLECT_SHOW_TUBE_FX_AMOUNT)
//	HSM_ApplyGamma(FragColor, DEFAULT_SRGB_GAMMA/DEFAULT_CRT_GAMMA - 0.05)
//
// The preset's HSM_REFLECT_SHOW_TUBE_FX_AMOUNT is 100/100, so only PostCRTPass
// is left: the post-crt canvas at mip 2, then pow(1/0.86667) = 1.15385.
const mbzLinearSrc = mbzGlassCommon + `

var GAMMA_P33 float

func mip2Texel(i float, j float) vec3 {
	var sum vec3 = vec3(0.0, 0.0, 0.0)
	for y := 0.0; y < 4.0; y += 1.0 {
		for x := 0.0; x < 4.0; x += 1.0 {
			sum = sum + image0Sample(vec2(i*4.0+x+0.5, j*4.0+y+0.5)).rgb
		}
	}
	return sum / 16.0
}

func LayerEffect(pos vec2) vec4 {
	size := rectSize()
	uv := pos / size
	isz := image0Size()

	// textureLod(..., 2): mip 2's texel is the 4x4 box of level 0, and the
	// sampler is linear, so blend the four mip texels around the position.
	qx := uv.x*isz.x*0.25 - 0.5
	qy := uv.y*isz.y*0.25 - 0.5
	nx := floor(isz.x*0.25)
	ny := floor(isz.y*0.25)
	i0 := clamp(floor(qx), 0.0, nx-1.0)
	j0 := clamp(floor(qy), 0.0, ny-1.0)
	i1 := clamp(i0+1.0, 0.0, nx-1.0)
	j1 := clamp(j0+1.0, 0.0, ny-1.0)
	fx := qx - floor(qx)
	fy := qy - floor(qy)

	var c00 vec3 = mip2Texel(i0, j0)
	var c10 vec3 = mip2Texel(i1, j0)
	var c01 vec3 = mip2Texel(i0, j1)
	var c11 vec3 = mip2Texel(i1, j1)
	var col vec3 = (c00*(1.0-fx)+c10*fx)*(1.0-fy) + (c01*(1.0-fx)+c11*fx)*fy

	return vec4(pow(clamp(col.x, 0.0, 1.0), GAMMA_P33),
		pow(clamp(col.y, 0.0, 1.0), GAMMA_P33),
		pow(clamp(col.z, 0.0, 1.0), GAMMA_P33), 1.0)
}
`

// Passes 34 and 35, blur-outside-screen.inc. The tube's curved coordinate gives
// the outside ratio, which picks the blur width (0.30-0.60 of a texel becomes a
// 0.0077-0.037 falloff) and how much of the blurred picture replaces the sharp
// one. Glass presets pin the falloff distance to 20.
const mbzBlurSrc = mbzGlassCommon + `

var SSX float
var SSY float
var SPX float
var SPY float
var TUBEX float
var TUBEY float
var OUTA float
var DIRX float
var DIRY float

func LayerEffect(pos vec2) vec4 {
	size := rectSize()
	uv := pos / size
	// vTexCoord = TexCoord * 1.0001 in Mega Bezel's vertex shaders.
	var sampleUV vec2 = uv * 1.0001
	v := vec2(uv.x, 1.0-uv.y)
	aspect := SSX*OUTA/SSY
	sc := vec2((v.x-SPX)/SSX, (v.y-SPY)/SSY)

	cs := curvedCoord(sc, 1.0, aspect)
	var edge vec2 = vec2(TUBEX/SSX, TUBEY/SSY)
	var tctr vec2 = (cs - vec2(0.5, 0.5))/edge
	var ov vec2 = tctr - clamp(tctr, vec2(-0.49, -0.49), vec2(0.49, 0.49))
	var ratio float = clamp(len2(ov)/0.805, 0.0, 1.0)

	var br float = clamp(ratio/0.2, 0.0, 1.0)
	br = qb(clamp(br-0.12, 0.0, 1.0), 0.05, 1.0)
	br = 0.3 + br*(0.6-0.3)

	var falloff float = (0.5 + 7.0*smoothstep(1.0, 0.6, br) + 10.0*smoothstep(0.6, 0.0, br)) / 100.0
	var blend float = smoothstep(-0.3, 0.3, qb(br, 0.5, 0.5))

	var sum vec3 = vec3(0.0, 0.0, 0.0)
	var kTotal float = 0.0
	for i := -12.0; i <= 12.0; i += 1.0 {
		var k float = exp(-falloff*i*i)
		kTotal = kTotal + k
		sum = sum + k*image0Sample((sampleUV+vec2(i*DIRX, i*DIRY))*image0Size()).rgb
	}
	var unblurred vec3 = image1Sample(sampleUV*image1Size()).rgb
	return vec4(mix(unblurred, sum/kTotal, blend), 1.0)
}
`
