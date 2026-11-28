package app

// The rest of Mega Bezel's glass chain: pass 36/37 (Royale's 9×9 gaussian blur at
// 128×128 and 12×12) and pass 38, reflection.inc's glass branch.
//
// 36/37: tex2Dblur9x9 with blur9_std_dev = 1.2259765625. The source folds the
// 9×9 gaussian into 5×5 bilinear samples whose weights are the gaussian ratios,
// so summing the 81 texels with exp(-(x²+y²)/2σ²) is the same sum.
//
// 38: the preset's own numbers. CORNER_FADE = 0 zeroes the corner reflection and
// VIGNETTE_AMOUNT = 0 the glass vignette shadow; NOISE_AMOUNT = 100 leaves only
// the stochastic taps; GLASS_BORDER_ON = 1 is the glass branch of the composite.
// Reflection is masked to the band between the tube and the bezel.

const mbzBlur9Src = `package main

var DX float
var DY float
var SIG float

func LayerEffect(pos vec2) vec4 {
	uv := pos / rectSize()
	var sum vec3 = vec3(0.0, 0.0, 0.0)
	var wsum float = 0.0
	var denom float = 0.5 / (SIG * SIG)
	for y := -4.0; y <= 4.0; y += 1.0 {
		for x := -4.0; x <= 4.0; x += 1.0 {
			var w float = exp(-(x*x + y*y) * denom)
			wsum = wsum + w
			sum = sum + w*image0Sample((uv+vec2(x*DX, y*DY))*image0Size()).rgb
		}
	}
	return vec4(sum/wsum, 1.0)
}
`

const mbzGlassSrc = `package main

var SSX float
var SSY float
var SPX float
var SPY float
var TUBEX float
var TUBEY float
var OUTA float
var AVGLUM float

func qb(x float, ax float, ay float) float {
	if ax == 0.5 {
		ax = ax + 0.00001
	}
	om2a := 1.0 - 2.0*ax
	t := (sqrt(ax*ax + om2a*x) - ax) / om2a
	return (1.0-2.0*ay)*(t*t) + 2.0*ay*t
}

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

func cornerMask(c vec2, aspect float, radius float, sharp float) float {
	nc := min(c, vec2(1.0, 1.0)-c) * vec2(aspect, 1.0)
	cd := max(radius/1000.0, (1.0-sharp)*0.01)
	nc = vec2(cd, cd) - min(nc, vec2(cd, cd))
	d := sqrt(dot(nc, nc))
	return clamp((cd-d)*(sharp*500.0+100.0), 0.0, 1.0)
}

func len2(v vec2) float { return sqrt(dot(v, v)) }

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

func LayerEffect(pos vec2) vec4 {
	size := rectSize()
	uv := pos / size
	v := vec2(uv.x, 1.0-uv.y)
	sc := vec2((v.x-SPX)/SSX, (v.y-SPY)/SSY)
	aspect := SSX*OUTA/SSY

	cs := curve2d(sc, aspect)
	var edge vec2 = vec2(TUBEX/SSX, TUBEY/SSY)
	var tcur vec2 = (cs - vec2(0.5, 0.5))/edge + vec2(0.5, 0.5)
	var tctr vec2 = tcur - vec2(0.5, 0.5)

	var radius float = 10.0
	var edgeCoord vec2 = tctr*(vec2(1.0, 1.0)-vec2(0.0245/aspect, 0.0245)) + vec2(0.5, 0.5)
	var edgeMask float = cornerMask(edgeCoord, aspect, radius, 0.30)
	var outsideTube float = 1.0 - cornerMask(tctr*1.002+vec2(0.5, 0.5), aspect, radius, 0.99)
	var outsideWider float = 1.0 - cornerMask(tctr*0.996+vec2(0.5, 0.5), aspect, radius, 0.9)
	var tubeMask float = 1.0 - outsideTube

	var ov vec2 = (tctr - clamp(tctr, vec2(-0.49, -0.49), vec2(0.49, 0.49))) * vec2(1.0/aspect, 1.0)
	var outsideRatio float = clamp(len2(ov)/0.805, 0, 1)

	// The corner crease, verbatim: the direction from the bezel's inner corner
	// to its outer one, then the masks that split sides from top and bottom.
	var shiftOff vec2 = vec2(0.0, 0.0) * TUBEY / 2.3
	if tcur.y < 0.5 {
		shiftOff = shiftOff * -1.0
	}
	var crease vec2 = (vec2(0.5, -0.5)+shiftOff)/vec2(3001.0, 3001.0) - vec2(0.5, -0.5)
	crease = crease * vec2(aspect, 1.0)
	var creaseLen float = len2(crease*0.9)
	var creaseAng float = atan(crease.y/crease.x)
	var creaseDir vec2 = vec2(cos(creaseAng), sin(creaseAng))
	var cornerPt vec2 = abs(tctr) - vec2(0.5, 0.5)
	var fadeToCorner float = qb(clamp(len2(ov)/(creaseLen*2.0), 0, 1), 0.5, 1.0)

	var widthInner float = 5.0*(SSX+SSY)*radius/10.0/250.0*1.2
	var widthOuter float = 1.6*(SSX+SSY)*radius*0.54/10.0/250.0*1.6
	var creaseWidth float = widthInner + fadeToCorner*(widthOuter-widthInner)

	var perp vec2 = norm2(vec2(creaseDir.y, creaseDir.x))
	var ptShift vec2 = cornerPt - perp*creaseWidth/2.0
	var dirShift vec2 = creaseDir - perp*creaseWidth/2.0
	var distShift float = distLine(ptShift.x, ptShift.y, 1.0, dirShift.y/dirShift.x, 0.0)

	var topHalf float = smoothstep(0.55, 0.5, tcur.y)
	var tbMask float = 1.0
	if dot(norm2(ptShift), norm2(dirShift)) > 0.0 {
		tbMask = 1.0 - smoothstep(0.0, creaseWidth/2.0, distShift)
	}
	var sidesMask float = 1.0 - tbMask
	var topMask float = topHalf * tbMask
	var bottomMask float = (1.0-topHalf) * tbMask

	// Reflection fades: radial from the screen's edges, then lateral along them.
	var radialSides float = 1.0 - qb(clamp(outsideRatio/1.4286, 0, 1), 0.0, 1.0)
	var radialTB float = 1.0 - qb(clamp(outsideRatio/0.8571, 0, 1), 0.0, 1.0)
	var radialMask float = clamp((1.0-sidesMask)*radialTB + sidesMask*radialSides, 0, 1)
	var radialInner float = clamp(0.3 + 0.7*qb(smoothstep(0.01, 0.3, outsideRatio/1.4286), 0.1, 0.3), 0, 1)
	var fadeDist float = smoothstep(0.0, 0.075, outsideRatio)
	var latDist float = 0.5*0.2 + fadeDist*0.5*0.2
	var edgePos float = -0.5/aspect
	var latTB float = smoothstep(0.5+latDist*0.5, 0.5-latDist*0.5, abs(tctr.x)+edgePos)
	var latSides float = smoothstep(0.5+latDist*0.5, 0.5-latDist*0.5, abs(tctr.y)+edgePos)
	var lateralMask float = (1.0-sidesMask)*latTB + sidesMask*latSides
	var combined float = radialMask * lateralMask
	var finalFade float = clamp(0.2*combined, 0, 1) + 1.0 - 0.2

	// The reflected picture: 12 stochastic taps of the blurred and diffused passes.
	var maxBlur float = qb(outsideRatio, 0.0, 0.3) * 3.0
	var pdist float = 0.03*maxBlur/12.0
	var accB vec3 = vec3(0.0, 0.0, 0.0)
	var accD vec3 = vec3(0.0, 0.0, 0.0)
	var rr float = sin(dot(uv, vec2(1233.224, 1743.335)))
	for i := 0.0; i < 12.0; i += 1.0 {
		rr = fract(3712.65*rr + 0.61432)
		var rx float = (rr-0.5)*2.0
		rr = fract(3712.65*rr + 0.61432)
		var ry float = (rr-0.5)*2.0
		var tap vec2 = abs(uv + vec2(rx, ry)*pdist)
		accB = accB + image0Sample(tap*image0Size()).rgb/12.0
		accD = accD + image1Sample(tap*image1Size()).rgb/12.0
	}

	var gs vec4 = image2Sample(uv*image2Size())
	var glow vec3 = vec3(pow(gs.x, 1.5), pow(gs.y, 1.5), pow(gs.z, 1.5))
	var latOuterGlow float = (lateralMask - 1.0)*0.8 + 1.0

	var bezelRefl vec3 = (1.5*accB + 0.5*accD) * finalFade
	bezelRefl = bezelRefl + 0.30*1.5*glow*radialInner*latOuterGlow
	var edgeRefl vec3 = 1.25*0.6*(accB + 0.5*accD)

	var refl vec3 = bezelRefl
	var areaMask float = outsideTube * outsideWider
	refl = 0.35*vec3(pow(refl.x, 0.9), pow(refl.y, 0.9), pow(refl.z, 0.9))
	refl = clamp(refl, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0)) * clamp(areaMask, 0, 1)
	var border vec3 = 0.35*vec3(pow(edgeRefl.x, 0.9), pow(edgeRefl.y, 0.9), pow(edgeRefl.z, 0.9))
	refl = mix(refl, border, edgeMask*outsideTube)

	// The edge's own glow: static, so a dark screen still shows the glass.
	var hiW float = 0.55
	var topHi float = 0.6*topMask*qb(smoothstep(hiW, 0.0, abs(tctr.x)), 0.8, 1.0)
	var botHi float = bottomMask*qb(smoothstep(hiW, 0.0, abs(tctr.x)), 0.8, 1.0)
	var sideHi float = 0.7*sidesMask*qb(smoothstep(hiW, 0.0, abs(tctr.y)), 0.8, 1.0)
	var edgeHi float = 0.9*edgeMask*(topHi+botHi+sideHi)
	var avgMult float = smoothstep(0.01, 0.5, pow(AVGLUM, 1.3))
	var edgeGlow vec3 = 0.4*edgeHi*outsideTube*(vec3(0.005, 0.005, 0.005) + (avgMult+0.5)*(2.0*glow+vec3(0.01, 0.01, 0.01)))
	edgeGlow = edgeGlow + 0.4*0.5*edgeHi*outsideTube*accD
	refl = refl + clamp(edgeGlow, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))

	var crt vec3 = layerSample(pos).rgb
	crt = crt * (1.0 - outsideWider)
	return vec4(crt*tubeMask + refl, 1.0)
}
`
