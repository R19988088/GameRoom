package app

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// interpTicks is what decides whether a core is slow enough to need a
// between-frame: two pages per 30 fps frame, three per 20 fps, and none at all
// for a core that already fills the window's ticks (59.6 Hz arcade boards
// included, whose 16.7 ms interval must never read as a gap).
func TestInterpTicks(t *testing.T) {
	cases := []struct {
		coreUs, winUs float64
		want          int
	}{
		{33333, 16667, 2}, // 30 fps on 60 Hz
		{50000, 16667, 3}, // 20 fps on 60 Hz
		{16667, 16667, 1}, // a core at the window's rate
		{16778, 16667, 1}, // 59.6 Hz on 60 Hz: judder, not a missing frame
		{0, 16667, 1},
		{33333, 0, 1},
		{200000, 16667, 4}, // past the limit, capped
	}
	for _, c := range cases {
		if got := interpTicks(c.coreUs, c.winUs); got != c.want {
			t.Fatalf("interpTicks(%v,%v) = %d, want %d", c.coreUs, c.winUs, got, c.want)
		}
	}
}

// one 30 fps frame on a 60 Hz page fills exactly one in-between, half way, and
// a 20 fps one fills two, at a third and two thirds: the pages of a frame add
// up to n, so the switch cannot drop its own rhythm when n changes.
func TestInterpWeights(t *testing.T) {
	a := &App{cfg: config{CRTTune: map[string]float32{interpKey: 1}}}
	a.interp.n = 2
	fills := 0
	for a.interpWeight() {
		fills++
	}
	if fills != 1 {
		t.Fatalf("n=2 filled %d pages, want 1", fills)
	}
	a.interp.gap = 0
	a.interp.n = 3
	fills = 0
	for a.interpWeight() {
		fills++
	}
	if fills != 2 {
		t.Fatalf("n=3 filled %d pages, want 2", fills)
	}

	// Switch off, or a core at the window's rate, fills nothing.
	a.cfg.CRTTune[interpKey] = 0
	if a.interpWeight() {
		t.Fatal("filled a page with the switch off")
	}
	a.cfg.CRTTune[interpKey] = 1
	a.interp.gap, a.interp.n = 0, 1
	if a.interpWeight() {
		t.Fatal("filled a page for a core at the window's rate")
	}
}

// the blend is the average: black and white frames make mid grey, and the
// shares of a three-page frame are a third and two thirds of the way to the
// newer picture.
func TestInterpBlend(t *testing.T) {
	black := image.NewRGBA(image.Rect(0, 0, 2, 2))
	white := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for i := range white.Pix {
		white.Pix[i] = 0xff
	}
	a := &App{cfg: config{CRTTune: map[string]float32{interpKey: 1}}}
	a.gameImg = image.NewRGBA(black.Bounds())
	a.gameBmp = ui.NewBitmap(black).Pixelated()

	a.interp.prev, a.interp.cur = copyRGBA(nil, black), copyRGBA(nil, white)
	a.interp.n, a.interp.gap = 2, 1
	if !a.interpBlend() {
		t.Fatal("blend refused a matched pair")
	}
	if got := a.gameImg.Pix[0]; got != 0x7f && got != 0x80 {
		t.Fatalf("half way between black and white is %v, want 127/128", got)
	}

	a.interp.n, a.interp.gap = 3, 1 // one third
	a.interpBlend()
	if got := a.gameImg.Pix[0]; got < 0x54 || got > 0x56 {
		t.Fatalf("a third of the way is %v, want 85", got)
	}
	a.interp.gap = 2 // two thirds
	a.interpBlend()
	if got := a.gameImg.Pix[0]; got < 0xa9 || got > 0xab {
		t.Fatalf("two thirds of the way is %v, want 170", got)
	}

	// A frame of another size is never blended onto the page's.
	a.interp.prev = image.NewRGBA(image.Rect(0, 0, 3, 3))
	if a.interpBlend() {
		t.Fatal("blended frames of two sizes")
	}
}

// interpTick learns the two intervals it needs from the pages themselves, and
// a page without a frame only moves the window's average.
func TestInterpTickLearns(t *testing.T) {
	a := &App{cfg: config{CRTTune: map[string]float32{interpKey: 1}}}
	base := time.Unix(0, 0)
	// Two ticks 16.7 ms apart, then a frame arrives 33 ms after the first one.
	a.interpTick(base, true)
	a.interpTick(base.Add(16667*time.Microsecond), false)
	a.interpTick(base.Add(33334*time.Microsecond), true)
	if a.interp.winUs < 16000 || a.interp.winUs > 17500 {
		t.Fatalf("window tick = %v µs", a.interp.winUs)
	}
	if a.interp.n != 2 {
		t.Fatalf("n = %d for a frame every other page, want 2", a.interp.n)
	}
	if a.interp.gap != 0 {
		t.Fatalf("gap = %d after a real frame, want 0", a.interp.gap)
	}
}
