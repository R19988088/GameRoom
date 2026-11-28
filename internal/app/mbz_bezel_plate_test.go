package app

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

// The generated bezel plate on its own: with a black picture the reflection and
// the tube contribute nothing, so every pixel outside the screen is the plate.
// That makes the structure readable as numbers instead of as a picture:
// top colour 0.5 x brightness, bottom 2.0 x, sides 1.0 x (bezel-images.inc),
// and the seam between screen and plate has to be brighter than the plate
// further out, because the plate carries its own specular line there.
func TestMBZBezelPlate(t *testing.T) {
	const w, h = 240, 135
	src := image.NewRGBA(image.Rect(0, 0, 320, 224))
	for y := 0; y < 224; y++ {
		for x := 0; x < 320; x++ {
			src.Set(x, y, color.RGBA{0, 0, 0, 255})
		}
	}
	a := &App{
		cfg:        config{FilterPreset: "mbz", FilterLevel: "full"},
		crt:        defaultCRT(),
		gameBmp:    ui.NewBitmap(src),
		gameImg:    src,
		gameFrames: 1,
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(w, h).Draw(func(p *ui.Painter, r ui.Rect) {
			a.paintGlass(p, w, h)
		})
	}, w, h)
	tt.Frame()

	img := tt.Image()
	if img == nil {
		t.Fatal("no frame")
	}
	lum := func(x, y int) float64 {
		r, g, b, _ := img.At(x, y).RGBA()
		return float64(r+g+b) / 3 / 65535
	}
	lin := func(v float64) float64 { return math.Pow(v, 2.2) }

	// The tube edge: walk in from the left along the middle row until the plate
	// stops and the (black) screen starts.
	edge := -1
	for x := 2; x < w/2; x++ {
		if lum(x, h/2) < 0.05 {
			edge = x
			break
		}
	}
	if edge < 8 {
		t.Fatalf("no plate on the left side (edge=%d)", edge)
	}

	top := lum(w/2, 2)
	bottom := lum(w/2, h-3)
	left := lum(2, h/2)
	right := lum(w-3, h/2)
	seam := lum(edge-1, h/2)
	plateFurtherOut := lum(edge-14, h/2)

	// The bevel's profile: brightness against distance from the seam, walking
	// outwards along the middle row. The seam is the brightest point, the frame
	// then falls away towards its outer edge (groove, bevel, ambient occlusion).
	var profile []float64
	var pdist []int
	for _, d := range []int{3, 6, 10, 14, 20, 28, 40, 60} {
		if edge-d <= 0 {
			continue
		}
		profile = append(profile, lum(edge-d, h/2))
		pdist = append(pdist, d)
	}
	t.Logf("bevel profile (distance from seam -> brightness): %v", pdist)
	t.Logf("                            %v", profile)
	// Corner crease: inside the top-left corner block both the top colour and
	// the side colour have to appear, because the crease runs diagonally
	// through it — that diagonal step is the corner shading.
	cMin, cMax := 1.0, 0.0
	for y := 0; y < 26; y++ {
		for x := 0; x < 26; x++ {
			v := lum(x, y)
			if v < cMin {
				cMin = v
			}
			if v > cMax {
				cMax = v
			}
		}
	}

	t.Logf("edge=%d top=%.3f bottom=%.3f left=%.3f right=%.3f seam=%.3f plate=%.3f corner=%.3f..%.3f",
		edge, top, bottom, left, right, seam, plateFurtherOut, cMin, cMax)

	if top < 0.06 || top > 0.35 {
		t.Fatalf("top of the plate is %.3f, expected the dark 0.5x band", top)
	}
	if bottom < 0.12 || bottom > 0.55 {
		t.Fatalf("bottom of the plate is %.3f, expected the 2.0x band", bottom)
	}
	if bottom < top*1.3 {
		t.Fatalf("bottom %.3f is not brighter than top %.3f: the top/bottom multiplier is lost", bottom, top)
	}
	// The 0.5x / 2.0x multipliers are a 4:1 ratio in linear light; the sRGB
	// encode flattens that, so the albedo check is done in linear space.
	if lin(bottom) < lin(top)*2.0 {
		t.Fatalf("bottom %.3f / top %.3f is only %.1fx apart in linear light, expected the 4x albedo",
			bottom, top, lin(bottom)/lin(top))
	}
	if left < 0.10 || left > 0.45 || right < 0.10 || right > 0.45 {
		t.Fatalf("sides are %.3f/%.3f, expected the 1.0x brightness band", left, right)
	}
	if seam < plateFurtherOut*1.15 {
		t.Fatalf("seam %.3f is not brighter than the plate at %.3f: the specular line is missing", seam, plateFurtherOut)
	}
	// The corner fold: the wedge falls into shadow while the fold line itself
	// carries a specular. Darker than the side, and a bright line inside it.
	sideAvg := (left + right) * 0.5
	if cMin > sideAvg*0.85 {
		t.Fatalf("corner wedge %.3f is not darker than the side %.3f: the fold casts no shadow", cMin, sideAvg)
	}
	if cMax < cMin*2.5 {
		t.Fatalf("corner is flat (%.3f..%.3f): the fold's specular line is missing", cMin, cMax)
	}
	if cMax < seam*0.9 {
		t.Fatalf("corner fold peaks at %.3f, the seam line is %.3f: the fold is not lit like a fold", cMax, seam)
	}
	// The bevel has to fall away outwards: the lip just outside the seam is the
	// brightest part of the frame, the far edge is the darkest.
	if len(profile) >= 5 {
		near, far := profile[1], profile[len(profile)-1]
		if far >= near*0.9 {
			t.Fatalf("bevel does not darken outwards: %.3f near the seam, %.3f at the outer edge (profile %v)",
				near, far, profile)
		}
	}
}
