package app

import (
	"math"
	"testing"
)

// mbzGeom is the one place the tube's rectangle is computed, so its numbers are
// checked here against the ones the accepted screen pass used.
func TestMBZGeom(t *testing.T) {
	const ar = 4.0 / 3.0
	cases := []struct {
		name         string
		w, h         float32
		ssx, ssy     float32
		spx, spy     float32
		tubex, tubey float32
	}{
		// 4:3 picture in a 4:3 window: half the height, centred.
		{"4:3", 320, 240, 0.5, 0.5, 0.25, 0.25, 0.5 + -0.000588/(4.0/3.0), 0.5 - 0.049},
		// 4:3 picture in a 16:9 window: the height is the box, the width is short.
		{"16:9", 320, 180, 0.5 * ar / (320.0 / 180.0), 0.5, (1 - 0.5*ar/(320.0/180.0)) / 2, 0.25, 0.5*ar/(320.0/180.0) + -0.000588/(320.0/180.0), 0.5 - 0.049},
	}
	for _, c := range cases {
		g := mbzGeom(c.w, c.h, 1, 320, 224, ar, 0.5, 0, 0, 0.05)
		if math.Abs(float64(g.ssx-c.ssx)) > 1e-6 || math.Abs(float64(g.ssy-c.ssy)) > 1e-6 {
			t.Errorf("%s: ss %v %v, want %v %v", c.name, g.ssx, g.ssy, c.ssx, c.ssy)
		}
		if math.Abs(float64(g.spx-c.spx)) > 1e-6 || math.Abs(float64(g.spy-c.spy)) > 1e-6 {
			t.Errorf("%s: sp %v %v, want %v %v", c.name, g.spx, g.spy, c.spx, c.spy)
		}
		if math.Abs(float64(g.tubex-c.tubex)) > 1e-6 || math.Abs(float64(g.tubey-c.tubey)) > 1e-6 {
			t.Errorf("%s: tube %v %v, want %v %v", c.name, g.tubex, g.tubey, c.tubex, c.tubey)
		}
		if g.outAspect != c.w/c.h {
			t.Errorf("%s: aspect %v, want %v", c.name, g.outAspect, c.w/c.h)
		}
	}
	// A game with no aspect of its own falls back to its pixels' shape: a 10:7
	// board in a 4:3 window is wider than the glass, so its height gives way.
	g := mbzGeom(320, 240, 1, 320, 224, 0, 0.5, 0, 0, 0.05)
	if math.Abs(float64(g.ssx-0.5)) > 1e-6 || math.Abs(float64(g.ssy-0.5*(4.0/3.0)/(320.0/224.0))) > 1e-6 {
		t.Errorf("bitmap aspect: ss %v %v", g.ssx, g.ssy)
	}
}
