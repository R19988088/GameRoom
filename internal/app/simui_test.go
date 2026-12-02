package app

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/R19988088/GameRoom/internal/library"
)

// dosLibrary is a DOS&PC98 shelf: two platforms of the same group, with both
// pictures of each game — SimUI's box cover and its title screen.
func dosLibrary() *library.Library {
	lib := &library.Library{
		Platforms: []library.Platform{
			{ID: 1, Key: "dos", Name: "DOS", Group: library.DOSGroup, Sort: 1},
			{ID: 2, Key: "pc98", Name: "PC98", Group: library.DOSGroup, Sort: 2},
		},
	}
	for i := 0; i < 18; i++ {
		key := "dos"
		if i%3 == 0 {
			key = "pc98"
		}
		stem := fmt.Sprintf("old%02d", i)
		lib.Games = append(lib.Games, library.Game{
			ID: i + 1, PlatformKey: key, Title: fmt.Sprintf("旧作 %02d", i),
			RomPath: key + "/" + stem + ".hdi",
			Cover:   "covers/" + key + "/" + stem + ".png",
			BoxArt:  "covers/" + key + "/" + stem + ".box.jpg",
		})
	}
	return lib
}

// TestDOSShelfOpensOnCovers: DOS&PC98 default to the game's box art, drawn as
// a portrait wall in SimUI's own shape, and the title screen is the other
// picture, not a row of words.
func TestDOSShelfOpensOnCovers(t *testing.T) {
	a := testApp(dosLibrary(), library.DOSGroup, "dos")
	if got := a.shelfMode(); got != viewCover {
		t.Fatalf("DOS opens as %q, want covers", got)
	}
	g := a.shown[0]
	if got := a.cardPicture(g); got != g.BoxArt {
		t.Errorf("cover mode draws %q, want the box %q", got, g.BoxArt)
	}
	a.stale = true
	tt := ui.NewTester(a.view, 849, 519)
	tt.Frame()

	if !a.simuiShelf() {
		t.Fatal("DOS&PC98 is not on the SimUI shelf")
	}
	if a.cols < 5 || a.cols > simuiCoverMaxCols {
		t.Errorf("DOS draws %d boxes across at 849, want a readable wall of 5–8", a.cols)
	}
	if a.tileW < 115 {
		t.Errorf("a box is %.0f wide, want it close to the other shelves' cards", a.tileW)
	}
	// A box is portrait: the picture is taller than the card is wide.
	if a.tileCoverH < a.tileW*1.3 {
		t.Errorf("a box picture is %.0f tall on a %.0f card, want portrait", a.tileCoverH, a.tileW)
	}
}

// TestModePillShowsTheTitleScreen: the pill swaps the box for the 640×400
// title screen, and the choice is kept for that shelf alone.
func TestModePillShowsTheTitleScreen(t *testing.T) {
	a := testApp(dosLibrary(), library.DOSGroup, "dos")
	tt := ui.NewTester(a.view, 849, 519)
	tt.Frame()
	if err := tt.Click("切换封面 / 标题画面"); err != nil {
		t.Fatalf("no mode pill: %v", err)
	}
	tt.Frame()

	if got := a.shelfMode(); got != viewShot {
		t.Fatalf("the shelf is %q after the click, want the title screen", got)
	}
	if a.cfg.View == nil || a.cfg.View.Modes[library.DOSGroup] != viewShot {
		t.Errorf("the shelf's mode was not kept: %+v", a.cfg.View)
	}
	g := a.shown[0]
	if got := a.cardPicture(g); got != g.Cover {
		t.Errorf("title mode draws %q, want the screen %q", got, g.Cover)
	}
	// A 640×400 screen is landscape: wider than it is tall, and the card's
	// picture is shorter than the box wall's.
	if a.tileCoverH >= a.tileW {
		t.Errorf("a title picture is %.0f tall on a %.0f card, want landscape", a.tileCoverH, a.tileW)
	}
	if a.tileCoverH >= float32(cardCoverH) {
		t.Errorf("the title screen is %.0f tall, want SimUI's compact card", a.tileCoverH)
	}

	// Another shelf has one picture only and is untouched.
	a.chooseGroup("console")
	if got := a.shelfMode(); got != viewCover {
		t.Errorf("a shelf with no box/title pair opens as %q", got)
	}
}

// TestCoverToneIsThePicturesOwnColour: the strip reads the dominant colour of
// the picture, not a fixed grey, and its letters are chosen to read on it.
func TestCoverToneIsThePicturesOwnColour(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			img.Set(x, y, color.RGBA{R: 190, G: 40, B: 60, A: 255})
		}
	}
	tone := coverTone(img)
	r, g, b, ok := hexRGB(tone)
	if !ok {
		t.Fatalf("coverTone = %q, not a colour", tone)
	}
	if r < 165 || r > 205 || g > 60 || b > 85 {
		t.Errorf("tone %q is not the picture's red", tone)
	}
	bg, fg := inkOn(tone)
	if bg != tone || fg != "#f4f4f8" {
		t.Errorf("inkOn(%q) = %q on %q, want white on the tone itself", tone, fg, bg)
	}
}

// TestChosenStripSwapsItsColours: chosen, the bar takes the letters' colour and
// the letters the bar's — the two are always still readable.
func TestChosenStripSwapsItsColours(t *testing.T) {
	bg, fg := inkOn("#1b2740")
	abg, afg := inverseInk(bg, fg)
	if abg != fg || afg != bg {
		t.Fatalf("inverseInk(%q, %q) = %q, %q", bg, fg, abg, afg)
	}
	if bg, fg := inkOn("#40c860"); fg != "#111116" {
		t.Errorf("bright green %q got %q letters, want dark ones", bg, fg)
	}
}

// TestModeKeepsTheCardChosen: flipping the picture leaves the cursor on the
// game that was being read, not back at the first card.
func TestModeKeepsTheCardChosen(t *testing.T) {
	a := testApp(dosLibrary(), library.DOSGroup, "dos")
	a.chosen, a.lastGame = 4, a.shown[4].ID
	a.places = map[string]place{}
	a.rememberPlace()
	a.stale = true
	a.toggleMode()
	if a.chosen != 4 {
		t.Errorf("the cursor moved to %d after the flip, want 4", a.chosen)
	}
	if !strings.Contains(a.status, "标题") {
		t.Errorf("the status does not say the picture: %q", a.status)
	}
}
