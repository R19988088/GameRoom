package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"

	"golang.org/x/image/draw"

	"github.com/egoist/mygo/ui"
)

// The covers' own colour is what the title strip under a card wears: the
// picture carries on into its name instead of stopping at a hard edge. SimUI
// did this with a flat grey bar on every card; here each card takes the tone of
// its own picture, so the wall of covers reads as one piece.
//
// The tone is found once, when the picture is decoded, and kept beside the
// bitmap. The strip's text colour is chosen against it, and when the card is
// chosen the two swap — the bar turns the colour of the letters and the letters
// the colour of the bar — so the picked card is the one card whose title is a
// solid block of its picture's colour.

// decodeCover turns the file's bytes into the bitmap the card draws and the
// cover's tone. A PNG or WebP is decoded once here, so its pixels can be read
// for the colour before they are shrunk for the card; a JPEG goes through the
// ui package's decoder, which honors its EXIF orientation, and is decoded a
// second time only to read the colour — there are few of those, and a rotated
// box scan is worse than a second decode.
func decodeCover(data []byte, maxSide int) (*ui.Bitmap, string) {
	if isJPEG(data) {
		b, _ := ui.DecodeBitmapScaled(data, maxSide)
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return b, ""
		}
		return b, coverTone(img)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		b, _ := ui.DecodeBitmapScaled(data, maxSide)
		return b, ""
	}
	tone := coverTone(img)
	return ui.NewBitmap(shrinkCover(img, maxSide)), tone
}

// isJPEG reports the JPEG magic: SOI, then a marker.
func isJPEG(data []byte) bool {
	return len(data) > 2 && data[0] == 0xFF && data[1] == 0xD8
}

// shrinkCover keeps a cover no longer on either side than maxSide, as the grid
// draws it. Averaging the pixels it covers would be softer, but the pictures
// are already far smaller than the card can show at 420.
func shrinkCover(img image.Image, maxSide int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if maxSide <= 0 || (w <= maxSide && h <= maxSide) {
		return img
	}
	nw, nh := maxSide, maxSide
	if w > h {
		nh = max(h*maxSide/w, 1)
	} else {
		nw = max(w*maxSide/h, 1)
	}
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
	return dst
}

// coverTone is the colour a cover is mostly made of: a 4-bit histogram over a
// 64×64 sampling of the picture, with saturated buckets given a little extra
// weight so a deep red cover is not read as the grey its highlights average to.
// A bucket that is almost grey only wins when it truly covers the picture; a
// coloured runner-up takes the strip otherwise, because a grey bar under a
// colourful poster looks like a mistake.
func coverTone(img image.Image) string {
	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return ""
	}
	type bucket struct {
		n, r, g, bl, sat int
	}
	hist := map[uint32]*bucket{}
	stepX := max(1, b.Dx()/64)
	stepY := max(1, b.Dy()/64)
	for y := b.Min.Y; y < b.Max.Y; y += stepY {
		for x := b.Min.X; x < b.Max.X; x += stepX {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if c.A < 48 {
				continue
			}
			key := uint32(c.R>>4)<<8 | uint32(c.G>>4)<<4 | uint32(c.B>>4)
			bb := hist[key]
			if bb == nil {
				bb = &bucket{}
				hist[key] = bb
			}
			bb.n++
			bb.r += int(c.R)
			bb.g += int(c.G)
			bb.bl += int(c.B)
			hi, lo := max(int(c.R), int(c.G), int(c.B)), min(int(c.R), int(c.G), int(c.B))
			bb.sat += hi - lo
		}
	}
	if len(hist) == 0 {
		return ""
	}

	var best, colourful *bucket
	bestScore, colourScore := -1.0, -1.0
	for _, bb := range hist {
		sat := float64(bb.sat) / float64(bb.n) // average max−min, 0…255
		score := float64(bb.n) * (1 + 0.35*sat/255)
		if score > bestScore {
			best, bestScore = bb, score
		}
		if sat >= 45 && score > colourScore {
			colourful, colourScore = bb, score
		}
	}
	if colourful != nil && float64(colourful.n) >= 0.30*float64(best.n) {
		// The coloured part is a real part of the picture, not a signature in a
		// corner: let it be the strip's tone.
		best = colourful
	}

	r := best.r / best.n
	g := best.g / best.n
	bl := best.bl / best.n
	// A near-black cover would give a black bar on a near-black window: lift it
	// just enough to read as a surface. A near-white one is softened the same
	// way the other side, so the strip has an edge of its own.
	lum := float64(0.2126*float64(r)+0.7152*float64(g)+0.0722*float64(bl)) / 255
	switch {
	case lum < 0.055:
		r, g, bl = mixChannel(r, 255, 0.14), mixChannel(g, 255, 0.14), mixChannel(bl, 255, 0.14)
	case lum > 0.94:
		r, g, bl = mixChannel(r, 0, 0.08), mixChannel(g, 0, 0.08), mixChannel(bl, 0, 0.08)
	}
	return fmt.Sprintf("#%02x%02x%02x", r, g, bl)
}

func mixChannel(v, toward int, t float64) int {
	return int(float64(v)*(1-t) + float64(toward)*t + 0.5)
}

// hexRGB reads "#rrggbb" (or "#rrggbbaa") into its three channels.
func hexRGB(s string) (int, int, int, bool) {
	if len(s) != 7 && len(s) != 9 {
		return 0, 0, 0, false
	}
	if s[0] != '#' {
		return 0, 0, 0, false
	}
	var r, g, b int
	if _, err := fmt.Sscanf(s[1:3], "%02x", &r); err != nil {
		return 0, 0, 0, false
	}
	if _, err := fmt.Sscanf(s[3:5], "%02x", &g); err != nil {
		return 0, 0, 0, false
	}
	if _, err := fmt.Sscanf(s[5:7], "%02x", &b); err != nil {
		return 0, 0, 0, false
	}
	return r, g, b, true
}

// relativeLum is WCAG's relative luminance of an sRGB colour: the channels are
// linearised before they are weighed, so a saturated green reads brighter than
// a saturated red of the same 0–255 value, as the eye sees it.
func relativeLum(r, g, b int) float64 {
	lin := func(v int) float64 {
		c := float64(v) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

// inkOn picks the letters for a strip of this colour: whichever of white and
// near-black contrasts more with it. That is not a fixed lightness threshold —
// a saturated green at 0.6 relative luminance wants black, while a deep red at
// 0.12 wants white — so the pair is computed, not guessed. The chosen card
// swaps the two, and a pair picked this way is still readable swapped.
func inkOn(bg string) (bgOut, fg string) {
	r, g, b, ok := hexRGB(bg)
	if !ok {
		return "#15161d", "#ececf1"
	}
	lum := relativeLum(r, g, b)
	onWhite := 1.05 / (lum + 0.05)
	onBlack := (lum + 0.05) / 0.05
	if onWhite >= onBlack {
		return bg, "#f4f4f8"
	}
	return bg, "#111116"
}

// inverseInk is the chosen card's strip: the bar takes the letters' colour and
// the letters the bar's. The two always contrast, so the picked title is never
// the one that cannot be read.
func inverseInk(bg, fg string) (string, string) {
	return fg, bg
}
