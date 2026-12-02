package app

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/R19988088/GameRoom/internal/library"
)

// TestArcadeKeepsTheFiveDayCardSize: the cover/title work is a DOS&PC98
// feature. Every other shelf keeps the card it had before it: 200 DIP minimum,
// 192 high, a 128 high cover. At 849 DIPs that is three cards, not six.
func TestArcadeKeepsTheFiveDayCardSize(t *testing.T) {
	lib := fakeLibrary()
	for i := 0; i < 6; i++ {
		lib.Games = append(lib.Games, library.Game{
			ID: 100 + i, PlatformKey: "arc", Menu: "SNK",
			Title: fmt.Sprintf("Extra %d", i), RomPath: fmt.Sprintf("arc/x%d.zip", i),
		})
	}
	a := testApp(lib, "arcade", "arc")
	a.stale = true
	tt := ui.NewTester(a.view, 849, 519)
	tt.Frame()
	if a.cols != 3 {
		t.Fatalf("849 DIPs gave %d columns, want the old 3", a.cols)
	}
	if a.tileW < 258 || a.tileW > 270 {
		t.Fatalf("card width %.1f, want about 264", a.tileW)
	}
	if a.tileH != cardH || a.tileCoverH != cardCoverH {
		t.Fatalf("card %.0f/cover %.0f, want the old %.0f/%.0f",
			a.tileH, a.tileCoverH, float32(cardH), float32(cardCoverH))
	}
	// Every game must be on a row, including the last one: a short last row
	// is what makes the wall look like it stopped early.
	seen := map[int]bool{}
	for _, ln := range a.lines {
		for _, idx := range ln.games {
			seen[idx] = true
		}
	}
	if len(seen) != len(a.shown) {
		t.Fatalf("%d of %d games are laid out", len(seen), len(a.shown))
	}
}

func TestScrollClampsAfterContentShrinks(t *testing.T) {
	a := testApp(fakeLibrary(), "arcade", "arc")
	tt := ui.NewTester(a.view, 849, 519)
	tt.Frame()
	// The old wall was scrolled to its end; the new one is shorter, as after
	// a cover/title switch or a resize. The body must not cut the lines from
	// an offset past the new end.
	a.scroll.Y = a.contentH + 500
	tt.Frame()
	maxY := max(float32(0), a.contentH-(519-34))
	if a.scroll.Y > maxY+0.5 {
		t.Fatalf("scroll left at %.1f, new end is %.1f", a.scroll.Y, maxY)
	}
	if _, ok := tt.Find("Game 8"); !ok {
		t.Fatalf("the last card is not on screen at the end of the wall")
	}
}
