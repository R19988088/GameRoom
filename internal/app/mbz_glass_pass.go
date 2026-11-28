package app

// Passes 36-38: the low resolution copies of the mirrored picture and the glass
// composite. The transcriptions follow MBZ's blurs/shaders/royale/blur9x9.slang
// (with include/blur-functions.h) and base/reflection.inc, with the preset's
// parameters folded in as the constants named in each comment.

// Passes 36 and 37, blur9x9.slang:
//
//	tex2Dblur9x9(Source, uv, SourceSize.xy, OutputSize.zw, blur9_std_dev)
//
// blur-functions.h expands that to a 25 sample bilinear scheme whose weights
// come from a 9x9 Gaussian; sampled directly it is exactly this 81 texel sum.
// The shader passes no sigma, so blur9_std_dev is the default, 1.7533203125.
// blur_dxdy = (SourceSize.xy * OutputSize.zw) * OutputSize.zw = 1/OutputSize.
const mbzBlur9Src = `package main

var SIGMA float
var DX float
var DY float

func LayerEffect(pos vec2) vec4 {
	size := rectSize()
	uv := pos / size
	var denom_inv float = -0.5 / (SIGMA * SIGMA)
	var sum vec3 = vec3(0.0, 0.0, 0.0)
	var wsum float = 0.0
	for y := -4.0; y <= 4.0; y += 1.0 {
		for x := -4.0; x <= 4.0; x += 1.0 {
			var w float = exp(denom_inv*(x*x+y*y))
			wsum = wsum + w
			sum = sum + w*image0Sample((uv+vec2(x*DX, y*DY))*image0Size()).rgb
		}
	}
	return vec4(sum/wsum, 1.0)
}
`

// Pass 38, reflection.inc. The composite keeps Mega Bezel's own masks and
// constants; the two places this port knowingly differs are noted in the
// progress document: there is no bezel artwork (so no background layer and no
// frame inner edge, both of which only exist outside the visible area), and the
// corner rotation offset assumes the preset's curvature mode 0.
const mbzGlassSrc = mbzGlassCommon + `

var SSX float
var SSY float
var SPX float
var SPY float
var TUBEX float
var TUBEY float
var OUTA float
var AVGLUM float
var SEAM float
var REFLCORNERFADE float
var REFLDIRECT float
var REFLDIFFUSED float
var REFLCORNERFADEDIST float

// HSM_GetStoichaicBlurredSample with HSM_REFLECT_NOISE_SAMPLES = 4 (> 2.5),
// which is twelve taps each weighted 1/12. HSM_rand is a chained inout float
// recurrence, so the twelve offsets are one deterministic sequence.
// p = blur_ratio * max_blur_size / SourceSize.y, and pass 38's source is pass
// 37, so SourceSize.y is 12 whatever size the window is.
// sdfFrameBox: signed distance to the screen's rounded rectangle, in the same
// units as tcur (whole height = 1). Negative inside the tube, positive outside.
func sdfFrameBox(u vec2, aspect float, r float) float {
	var qx float = abs(u.x)*aspect - (0.5*aspect - r)
	var qy float = abs(u.y) - (0.5 - r)
	var px float
	if qx > 0.0 {
		px = qx
	}
	var py float
	if qy > 0.0 {
		py = qy
	}
	var outside float = sqrt(px*px + py*py)
	var inner float = qx
	if qy > qx {
		inner = qy
	}
	if inner > 0.0 {
		inner = 0.0
	}
	return outside + inner - r
}

// bevH: the frame's cross section, height in the same units as the distance.
// It rises to a lip just outside the seam, then falls away towards the window
// edge, so the surface turns outwards as it goes: the lip catches the light and
// the outer reach of the frame sits in its own shadow.
func bevH(s float) float {
	var lip float = 0.055*smoothstep(0.004, 0.055, s)
	var fall float = -0.085*smoothstep(0.06, 0.34, s)
	return lip + fall
}

func pow3c(c vec3, e float) vec3 {
	return vec3(pow(c.x, e), pow(c.y, e), pow(c.z, e))
}

func scatterOffsets(coord vec2, maxBlur float) vec3 {
	var r float = sin(dot(coord, vec2(1233.224, 1743.335)))
	var sum vec3 = vec3(0.0, 0.0, 0.0)
	var p float = 0.03 * maxBlur / 12.0
	for i := 0.0; i < 12.0; i += 1.0 {
		r = fract(3712.65*r + 0.61432)
		var rx float = (r - 0.5) * 2.0
		r = fract(3712.65*r + 0.61432)
		var ry float = (r - 0.5) * 2.0
		var c vec2 = abs(coord + vec2(rx, ry)*p)
		sum = sum + image0Sample(c*image0Size()).rgb / 12.0
	}
	return sum
}

func scatterDiffused(coord vec2, maxBlur float) vec3 {
	var r float = sin(dot(coord, vec2(1233.224, 1743.335)))
	var sum vec3 = vec3(0.0, 0.0, 0.0)
	var p float = 0.03 * maxBlur / 12.0
	for i := 0.0; i < 12.0; i += 1.0 {
		r = fract(3712.65*r + 0.61432)
		var rx float = (r - 0.5) * 2.0
		r = fract(3712.65*r + 0.61432)
		var ry float = (r - 0.5) * 2.0
		var c vec2 = abs(coord + vec2(rx, ry)*p)
		sum = sum + image1Sample(c*image1Size()).rgb / 12.0
	}
	return sum
}

func LayerEffect(pos vec2) vec4 {
	size := rectSize()
	uv := pos / size

	// UNFLIPPED_VIEWPORT_COORD = vTexCoord * 1.0001 in Mega Bezel's vertex
	// shader; every texture lookup below uses it. The masks use the viewport
	// coordinate in its own orientation (y = 0 at the top), which is what Mega
	// Bezel's tube_curved_coord is too — only the screen pass needs the flip
	// back into bitmap rows.
	var coord vec2 = uv * 1.0001
	v := uv
	aspect := SSX*OUTA/SSY
	sc := vec2((v.x-SPX)/SSX, (v.y-SPY)/SSY)

	// HSM_GetTubeCurvedCoord(TUBE_DIFFUSE_COORD, 1, TUBE_DIFFUSE_SCALE,
	// TUBE_SCALE, TUBE_DIFFUSE_ASPECT, 1): curve the diffuse coordinate, then
	// pull it back in by the tube's black edge.
	cs := curvedCoord(sc, 1.0, aspect)
	var edge vec2 = vec2(TUBEX/SSX, TUBEY/SSY)
	var tcur vec2 = (cs - vec2(0.5, 0.5))/edge + vec2(0.5, 0.5)
	var tctr vec2 = tcur - vec2(0.5, 0.5)

	// outermap: 0.5 of the tube to 2.3x its size, minus the screen's own box.
	var ov2 vec2 = (tctr - clamp(tctr, vec2(-0.49, -0.49), vec2(0.49, 0.49)))*vec2(1.0/aspect, 1.0)
	var outsideRatio float = clamp(len2(ov2)/0.805, 0.0, 1.0)

	// Masks. BZL_INNER_CORNER_RADIUS_SCALE 100/100, GLOBAL_CORNER_RADIUS 10,
	// BZL_INNER_EDGE_THICKNESS 350 x 0.00007, BZL_INNER_EDGE_SHARPNESS 30/100.
	var radius float = 10.0
	var edgeCoord vec2 = tctr*(vec2(1.0, 1.0) - vec2(0.0245/aspect, 0.0245)) + vec2(0.5, 0.5)
	var edgeMask float = cornerMask(edgeCoord, aspect, radius, 0.30)
	var outsideTube float = 1.0 - cornerMask(tctr*1.002 + vec2(0.5, 0.5), aspect, radius, 0.99)
	var outsideWider float = 1.0 - cornerMask(tctr*0.996 + vec2(0.5, 0.5), aspect, radius, 0.90)
	var tubeMask float = 1.0 - outsideTube

	// Corner crease: the direction from the inner corner to the bezel's outer
	// corner, which splits each corner into sides and top/bottom. The bezel's
	// outer position is 0, so its shift term drops out. The preset sets
	// BZL_WIDTH and BZL_HEIGHT to 3000, i.e. 3000 * 0.0008624 / 0.0008732 =
	// 2.5872 / 2.6196, so the divisors are BZL_HEIGHT + 1 and BZL_WIDTH + 1.
	var crease vec2 = vec2(0.5, -0.5)/vec2(3.6196, 3.5872) - vec2(0.5, -0.5)
	crease = crease*vec2(aspect, 1.0)
	var aspOffset float = 1.5
	if aspect > 1.0 {
		aspOffset = 0.9
	}
	var creaseLen float = len2(crease*aspOffset)
	// The preset leaves the corner rotation offsets at 0, and its +2/+3 degree
	// correction only exists for the 3D curvature modes; this app curves its
	// tube in 2D, which is Mega Bezel's mode 1 and needs no correction.
	var angle float = atan(crease.y/crease.x)/6.2830*360.0
	var rads float = angle/360.0*6.2830
	crease = vec2(cos(rads), sin(rads))

	var ocw vec2 = abs(tctr) - vec2(0.5, 0.5)
	// The corner fade mask itself is dropped: CORNER_FADE is 0 in this preset, so
	// the only branch that reads it multiplies it away.

	// fade_out_to_corner for the corner fade widths; 5.0 inner and 1.6 outer
	// spread, 1.0 falloff.
	var fadeToCorner float = qb(clamp(len2(ov2)/(creaseLen*2.0), 0.0, 1.0), 0.5, 1.0)
	var wInner float = 5.0*(SSX+SSY)*radius/10.0/250.0*1.2
	var wOuter float = 1.6*(SSX+SSY)*10.0*0.54/10.0/250.0*1.6
	var wCrease float = wInner + fadeToCorner*(wOuter-wInner)

	var perp vec2 = norm2(vec2(crease.y, crease.x))
	var shifted vec2 = ocw - perp*(wCrease*0.5)
	var dirShifted vec2 = crease - perp*(wCrease*0.5)
	var distShifted float = distLine(shifted.x, shifted.y, 1.0, dirShifted.y/dirShifted.x, 0.0)
	// reflection.inc's distance_from_crease: the unshifted crease line.
	var distCrease float = distLine(ocw.x, ocw.y, 1.0, crease.y/crease.x, 0.0)

	var topHalf float = smoothstep(0.55, 0.5, tcur.y)

	// ---- the corner fold: reflection.inc's corner crease ----
	// corner_mask = smoothstep(corner_fade_width/2, 0, distance_from_crease): one
	// on the fold line, receding to nothing over half the crease width. It splits
	// into the top and bottom corner masks, which is what the corner reflection
	// and the corner's own light are gated by.
	var cornerLine float = smoothstep(wCrease*0.5, 0.0, distCrease)
	var topCornerMask float = cornerLine*topHalf
	var botCornerMask float = cornerLine*(1.0-topHalf)
	// The corner's darkening: outside the fold line the corner wedge turns away.

	var tbvs float = 1.0
	if dot(norm2(shifted), norm2(dirShifted)) > 0.0 {
		tbvs = 1.0 - smoothstep(0.0, wCrease*0.5, distShifted)
	}
	var sidesMask float = 1.0 - tbvs
	var topMask float = topHalf*tbvs
	var bottomMask float = (1.0-topHalf)*tbvs

	// ---- edge_highlight_mask (reflection.inc, glass border branch) ----
	var hiW float = 0.55
	var topHi float = 0.6*topMask*qb(smoothstep(hiW, 0.0, abs(tctr.x)), 0.8, 1.0)
	var botHi float = bottomMask*qb(smoothstep(hiW, 0.0, abs(tctr.x)), 0.8, 1.0)
	var sidesHi float = 0.7*sidesMask*qb(smoothstep(hiW, 0.0, abs(tctr.y)), 0.8, 1.0)
	var edgeHighlightMask float = 0.9*edgeMask*(topHi+botHi+sidesHi)

	// reflection.inc's fades: RADIAL_FADE_WIDTH 500/100, HEIGHT 300/100 with
	// radial_fade_speed 100 (control point 0), LATERAL_OUTER_FADE_POSITION -0.5,
	// LATERAL_OUTER_FADE_DISTANCE 0.2, FADE_AMOUNT 0.2.
	var radialSides float = 1.0 - qb(clamp(outsideRatio/1.42857, 0.0, 1.0), 0.0, 1.0)
	var radialTB float = 1.0 - qb(clamp(outsideRatio/0.85714, 0.0, 1.0), 0.0, 1.0)
	var radialMask float = clamp((1.0-sidesMask)*radialTB+sidesMask*radialSides, 0.0, 1.0)
	var radialInner float = clamp(0.3+0.7*qb(smoothstep(0.01, 0.3, outsideRatio/1.42857), 0.1, 0.3), 0.0, 1.0)
	var distanceRatio float = smoothstep(0.0, 0.075, outsideRatio)
	var latDist float = 0.5*0.2 + distanceRatio*0.5*0.2
	var latHalf float = 0.5*latDist*0.5
	var latSides float = smoothstep(0.5+latHalf, 0.5-latHalf, abs(tctr.x)+(-0.5)/aspect)
	var latTB float = smoothstep(0.5+latHalf, 0.5-latHalf, abs(tctr.y)+(-0.5)/aspect)
	var latMask float = (1.0-sidesMask)*latSides + sidesMask*latTB
	var combined float = radialMask*latMask
	var finalFade float = clamp(0.2*combined, 0.0, 1.0) + 1.0 - 0.2
	var latGlow float = (latMask-1.0)*0.8 + 1.0

	// ---- reflection ----
	var blurred vec3 = image0Sample(coord*image0Size()).rgb
	var diffused vec3 = image1Sample(coord*image1Size()).rgb
	var glowSample vec3 = image2Sample(coord*image2Size()).rgb
	var glowCol vec3 = pow3c(glowSample, 1.5)
	var maxBlur float = qb(outsideRatio, 0.0, 0.3)*3.0
	var blurredBlend vec3 = scatterOffsets(coord, maxBlur)
	var diffusedBlend vec3 = scatterDiffused(coord, maxBlur)
	var avgLumMult float = smoothstep(0.01, 0.5, pow(AVGLUM, 1.3))

	// The corner fold is fed from the fullscreen glow pass: corner_mask is the
	// crease line itself, and CORNER_FADE is applied twice, once inside the mask
	// and once as the weight.
	var fadeToCornerRefl float = smoothstep(0.5*REFLCORNERFADEDIST, -0.5*REFLCORNERFADEDIST, outsideRatio)
	var cornerFadeMask float = (topCornerMask+botCornerMask)*REFLCORNERFADE*fadeToCornerRefl*2.0
	var cornerRefl vec3 = glowSample

	var bezelRefl vec3 = (REFLDIRECT*blurredBlend + REFLDIFFUSED*diffusedBlend)*finalFade
	bezelRefl = bezelRefl + REFLCORNERFADE*100.0*cornerRefl*cornerFadeMask
	bezelRefl = bezelRefl + 0.3*1.5*glowCol*radialInner*latGlow

	var edgeRefl vec3 = 1.25*0.6*(blurred + 0.5*diffused)
	var refl vec3 = clamp(0.35*pow3c(bezelRefl, 0.9), vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))
	refl = refl*(outsideTube*outsideWider)
	var border vec3 = 0.35*pow3c(edgeRefl, 0.9)
	var mixAmt float = clamp(edgeMask*outsideTube, 0.0, 1.0)
	refl = vec3(mix(refl.x, border.x, mixAmt), mix(refl.y, border.y, mixAmt), mix(refl.z, border.z, mixAmt))
	var edgeGlow vec3 = 0.4*edgeHighlightMask*outsideTube*(vec3(0.005, 0.005, 0.005) + (avgLumMult+0.5)*(glowCol*2.0+vec3(0.01, 0.01, 0.01)))
	edgeGlow = edgeGlow + 0.4*0.5*edgeHighlightMask*outsideTube*diffused
	refl = refl + clamp(edgeGlow, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))

	// ---- CRT: tube_edge_shadow_mult * (1 - outside_tube_mask_wider), then TUBE_MASK ----
	var crt vec3 = layerSample(pos*1.0001).rgb
	crt = crt*(1.0-outsideWider)
	crt = crt*tubeMask
	crt = clamp(crt, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))

	// ---- the background layer: BackgroundImage = TopLayerImageGradient (its
	// pixels are 8/255), at BG_OPACITY 1 with BLEND_MODE 1, premultiplied ----
	var bg vec3 = vec3(0.0, 0.0, 0.0)
	var bgA float = outsideWider*(1.0-edgeMask)
	var outLin vec3 = crt*(1.0-bgA) + bg
	var out vec3 = clamp(outLin, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0)) + refl

	var disp vec3 = pow3c(max(out, vec3(0.0, 0.0, 0.0)), 0.45454545)
	return vec4(disp, 1.0)
}
`
