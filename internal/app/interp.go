package app

// 补帧到60: the picture a core slower than the window leaves standing.
//
// A 30 fps core hands the page one new frame per two window ticks, and the tick
// in between used to draw the same picture again — the game reads as 30 fps on
// a 60 Hz screen. With the FRAME_INTERP switch on, that empty tick is filled
// with the frame halfway between the last two, so the motion steps twice as
// often: A, (A+B)/2, B, (B+C)/2, C ... It is a blend, not motion compensation,
// so it costs one copy of the picture per tick and adds no latency beyond the
// tick it fills (the same trade RetroArch's own interpolation makes).
//
// The number of in-betweens is learned, never configured: the window tick and
// the core's frame interval are both measured, and their ratio says how many
// pages one core frame spans. 30 fps on 60 Hz is two, 20 fps is three, and a
// core that already runs at the window's rate measures one, which fills
// nothing — so the 59.6 Hz arcade boards keep their own rhythm instead of
// getting a random duplicate frame.

import (
	"fmt"
	"image"
	"math"
	"os"
	"strconv"
	"time"

	"github.com/egoist/mygo"
)

// interpKey is the panel's own switch: a knob like any other, so it lives in
// the 滤镜 box and is saved with the group, but it never reaches a shader —
// the three places that hand knobs to a pass skip it.
const interpKey = "FRAME_INTERP"

// interpMax is how many pages one core frame may be stretched over. Two covers
// 30 fps on 60 Hz, three 20 fps; four is the limit where a blended copy still
// reads better than the game standing still, and below that a core is too slow
// for a blend to be worth drawing.
const interpMax = 4

// interpState is the last two frames the core drew, and the tick lengths that
// say how far apart they are.
type interpState struct {
	prev, cur *image.RGBA // cur is the latest real frame, prev the one before it

	lastTick, lastReal time.Time
	winUs, coreUs      float64 // EMA of the window tick and the core's interval, µs
	n, gap             int     // pages per core frame, and the page being filled
	nlog               int     // frames seen, so the debug line is not every one
}

// interpOn reports the player's switch. A forced run counts as on, so the fill
// can be seen on a core that never leaves a gap.
func (a *App) interpOn() bool {
	if v := os.Getenv("GAMEROOM_INTERP_FORCE"); v == "2" || v == "3" || v == "4" {
		return true
	}
	return a.value(interpKey) > 0.5
}

// interpTick measures this page. real says a new frame arrived on it.
func (a *App) interpTick(now time.Time, real bool) {
	st := &a.interp
	if !st.lastTick.IsZero() {
		if dt := float64(now.Sub(st.lastTick).Microseconds()); dt > 4000 && dt < 150000 {
			st.winUs = ema(st.winUs, dt)
		}
	}
	st.lastTick = now
	if !real {
		return
	}
	if !st.lastReal.IsZero() {
		if dt := float64(now.Sub(st.lastReal).Microseconds()); dt > 4000 && dt < 300000 {
			st.coreUs = ema(st.coreUs, dt)
		}
	}
	st.lastReal = now
	st.gap = 0
	st.n = interpTicks(st.coreUs, st.winUs)
	st.nlog++
	if st.nlog%20 == 1 {
		interpDebug("real core=%.1fms window=%.1fms n=%d", st.coreUs/1000, st.winUs/1000, st.n)
	}
}

// interpTicker asks for the page between two core frames. The page is only
// built when something asks for it, and a core slower than the screen leaves
// nothing asking for that half of the tick — its frame would be drawn once and
// the screen would wait. With 补帧到60 on, a timer pokes the window at the
// screen's rate so the page builder runs on the empty tick and fills it; a core
// that already fills the window is left alone, because its own frames are the
// pages. The poke runs on the main thread, where the app's state is read.
func (a *App) interpTicker() {
	t := time.NewTicker(12 * time.Millisecond)
	defer t.Stop()
	for range t.C {
		mygo.RunOnMain(func() {
			if !a.interpWanted() {
				return
			}
			a.win.Invalidate()
		})
	}
}

// interpWanted is whether a page may be asked for between two frames: the switch
// is on, a game is running, and its core is slow enough that one of its frames
// spans more than a single page.
func (a *App) interpWanted() bool {
	if a.win == nil || a.core == nil || a.gameBmp == nil || !a.interpOn() {
		return false
	}
	if v := os.Getenv("GAMEROOM_INTERP_FORCE"); v == "2" || v == "3" || v == "4" {
		return true
	}
	fps := a.core.FPS()
	return fps > 0 && fps < 45
}

// interpDebug appends a line to the file GAMEROOM_INTERP_DEBUG names. The
// win32gui build has no console, so a file is the only way a run can be read
// back; with the variable unset it costs one getenv and nothing else.
func interpDebug(format string, args ...any) {
	path := os.Getenv("GAMEROOM_INTERP_DEBUG")
	if path == "" || path == "0" {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	fmt.Fprintf(f, format+"\n", args...)
	f.Close()
}

// ema folds one sample into the average, and takes the first one as it is.
func ema(avg, v float64) float64 {
	if avg == 0 {
		return v
	}
	return avg*0.85 + v*0.15
}

// interpTicks is how many window ticks one core frame spans. Below 1.6 there is
// no gap to fill, so it answers one: a core at the window's rate is drawn as it
// always was.
func interpTicks(coreUs, winUs float64) int {
	// GAMEROOM_INTERP_FORCE=2 (or 3, 4) pins the pages per frame, so a run on a
	// core that already fills the window can still show what the fill looks
	// like — the check a test needs and the switch never uses.
	if v := os.Getenv("GAMEROOM_INTERP_FORCE"); v == "2" || v == "3" || v == "4" {
		n, _ := strconv.Atoi(v)
		return n
	}
	if coreUs <= 0 || winUs <= 0 {
		return 1
	}
	ratio := coreUs / winUs
	if ratio < 1.6 {
		return 1
	}
	n := int(math.Round(ratio))
	if n > interpMax {
		n = interpMax
	}
	return n
}

// interpKeep remembers the frame about to be replaced, and then the new one.
// The previous frame is taken from cur, not from a.gameImg, because a page that
// was filled with a blend leaves the blend in the image the bitmap reads.
func (a *App) interpKeep(before bool) {
	st := &a.interp
	if a.gameImg == nil {
		return
	}
	if before {
		st.prev = copyRGBA(st.prev, st.cur)
		if st.prev == nil {
			st.prev = copyRGBA(nil, a.gameImg)
		}
		return
	}
	st.cur = copyRGBA(st.cur, a.gameImg)
}

// interpWeight is the share of the new frame for the page being filled: 1/2 for
// the one page a 30 fps core leaves, 1/3 and then 2/3 for a 20 fps one.
func (a *App) interpWeight() bool {
	st := &a.interp
	if !a.interpOn() || st.n < 2 || st.gap >= st.n-1 {
		return false
	}
	st.gap++
	return true
}

// interpBlend writes the frame between prev and cur into the image the bitmap
// reads, at w of the way to cur, and hands it to the page.
func (a *App) interpBlend() bool {
	st := &a.interp
	if st.prev == nil || st.cur == nil || a.gameImg == nil || a.gameBmp == nil {
		return false
	}
	dst, cur, prev := a.gameImg, st.cur, st.prev
	if dst.Bounds() != cur.Bounds() || prev.Bounds() != cur.Bounds() {
		return false
	}
	interpDebug("page %d/%d core=%.1fms window=%.1fms", st.gap, st.n, st.coreUs/1000, st.winUs/1000)
	// Weights are the tick's share as a whole number out of n, so the arithmetic
	// stays integer: 1/2 is one of two, 2/3 two of three.
	num, den := 1, 2
	if st.n > 0 {
		num, den = st.gap, st.n
	}
	hi, lo := num, den-num
	pc, pp := cur.Pix, prev.Pix
	dp := dst.Pix
	for i := 0; i+3 < len(dp); i += 4 {
		dp[i+0] = uint8((int(pc[i+0])*hi + int(pp[i+0])*lo) / den)
		dp[i+1] = uint8((int(pc[i+1])*hi + int(pp[i+1])*lo) / den)
		dp[i+2] = uint8((int(pc[i+2])*hi + int(pp[i+2])*lo) / den)
		dp[i+3] = 0xff
	}
	a.gameBmp.Update(dst)
	return true
}

// copyRGBA writes src into dst, reusing dst when its shape fits.
func copyRGBA(dst, src *image.RGBA) *image.RGBA {
	if src == nil {
		return nil
	}
	b := src.Bounds()
	if dst == nil || dst.Bounds().Size() != b.Size() {
		dst = image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	}
	copy(dst.Pix, src.Pix)
	return dst
}
