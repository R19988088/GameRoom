package app

// Mega Bezel's glass passes, taken from the preset's own chain:
//   pass 33 shaders/base/linearize-crt.inc       (800×600)
//   pass 34/35 shaders/base/blur-outside-screen.inc, horizontal then vertical
// Each formula below is the source's, with the preset's numbers:
//   DEFAULT_SRGB_GAMMA 2.2, DEFAULT_CRT_GAMMA 2.4 -> apply_gamma(2.2/2.4-0.05)
//   HSM_REFLECT_BLUR_NUM_SAMPLES 12
//   HSM_REFLECT_BLUR_MIN 0.30, HSM_REFLECT_BLUR_MAX 0.60
//   HSM_GLASS_BORDER_ON 1 -> hbl_sharpness_falloff_distance = 20
//   outermap_scale 2.3 -> outermap_range = 0.5*2.3*0.7 = 0.805
// The blur's step is one texel of its own pass (global.SourceSize.z/w),
// so the pass size is a real parameter, not a scale factor.

const mbzLinearSrc = `package main

func LayerEffect(pos vec2) vec4 {
	uv := pos / rectSize()
	c := image0Sample(uv * image0Size())
	return vec4(pow(c.x, 1.1538), pow(c.y, 1.1538), pow(c.z, 1.1538), 1.0)
}
`

const mbzBlurSrc = `package main

var SSX float
var SPX float
var SSY float
var SPY float
var TUBEX float
var TUBEY float
var OUTA float
var NUM float
var DIRX float
var DIRY float

// HHLP_QuadraticBezier: the control point is solved for t, not stepped.
func qb(x float, ax float, ay float) float {
	if ax == 0.5 {
		ax = ax + 0.00001
	}
	om2a := 1.0 - 2.0*ax
	t := (sqrt(ax*ax + om2a*x) - ax) / om2a
	return (1.0-2.0*ay)*(t*t) + 2.0*ay*t
}

func exp2c(x float) float { return pow(2.0, x) }

// HSM_GetCrtPiCurvedCoord and HSM_Get2DCurvedCoord at curvature 100%.
func crtPi(c vec2, curv vec2) vec2 {
	k := curv * 5.0
	bar := vec2(1.0, 1.0) - 0.23*k
	c2 := c - vec2(0.5, 0.5)
	rsq := c2.x*c2.x + c2.y*c2.y
	c2 = c2 + c2*(k*rsq)
	c2 = c2 * bar
	return c2 + vec2(0.5, 0.5)
}

func curve2d(c vec2, aspect float) vec2 {
	var curv vec2 = vec2(0.03, 0.04)
	if aspect < 1.0 {
		curv = vec2(0.04, 0.03)
	}
	cc := crtPi(c, curv) - vec2(0.5, 0.5)
	re := crtPi(vec2(1.0, 0.5), curv) - vec2(0.5, 0.5)
	be := crtPi(vec2(0.5, 1.0), curv) - vec2(0.5, 0.5)
	return vec2(cc.x*0.5/re.x, cc.y*0.5/be.y) + vec2(0.5, 0.5)
}

func LayerEffect(pos vec2) vec4 {
	size := rectSize()
	uv := pos / size
	v := vec2(uv.x, 1.0-uv.y)
	sc := vec2((v.x-SPX)/SSX, (v.y-SPY)/SSY)
	cs := curve2d(sc, SSX*OUTA/SSY)

	var edge vec2 = vec2(TUBEX/SSX, TUBEY/SSY)
	var tc vec2 = (cs - vec2(0.5, 0.5)) / edge + vec2(0.5, 0.5)
	var tctr vec2 = tc - vec2(0.5, 0.5)

	var ov vec2 = (tctr - clamp(tctr, vec2(-0.49, -0.49), vec2(0.49, 0.49))) * vec2(1.0/(SSX*OUTA/SSY), 1.0)
	var ratio float = clamp(sqrt(dot(ov, ov))/0.805, 0, 1)

	var br float = clamp(ratio/0.20, 0, 1)
	br = qb(clamp(br-0.12, 0, 1), 0.05, 1.0)
	br = 0.30 + br*(0.60-0.30)

	var fall float = (0.5 + 7.0*smoothstep(1.0, 0.6, br) + 10.0*smoothstep(0.6, 0.0, br)) / 100.0
	var blend float = smoothstep(-0.3, 0.3, qb(br, 0.5, 0.5))

	var acc vec3 = vec3(0.0, 0.0, 0.0)
	var kt float = 0.0
	for i := -NUM; i <= NUM; i += 1.0 {
		var k float = exp(-fall*i*i)
		kt = kt + k
		acc = acc + k*image0Sample((uv+vec2(i*DIRX, i*DIRY))*image0Size()).rgb
	}
	var blurc vec3 = acc / kt
	var unblur vec3 = image1Sample(uv * image1Size()).rgb
	return vec4(mix(unblur, blurc, blend), 1.0)
}
`
