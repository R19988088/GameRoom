package app

import "testing"

// TestPlaceMemoryPerChip: reading down a publisher and switching to another one
// must not cost the first one's place. Coming back lands on the same card at the
// same scroll, which is what the launcher keeps between starts and games.
func TestPlaceMemoryPerChip(t *testing.T) {
	a := testApp(threeMakers(), "arcade", "arc")
	a.layout(1500)
	a.chooseMenu("CAPCOM")
	a.layout(1500)

	// Scroll past the first two cards and take the second one.
	a.scroll.Y = 123
	a.chosen = 1
	a.lastGame = a.shown[1].ID
	a.rememberPlace()

	a.chooseMenu("SNK")
	a.layout(1500)
	if a.scroll.Y != 0 {
		t.Errorf("a chip never visited opened at %v, want the top", a.scroll.Y)
	}

	a.chooseMenu("CAPCOM")
	a.layout(1500)
	if a.scroll.Y != 123 {
		t.Errorf("CAPCOM came back at %v, want 123", a.scroll.Y)
	}
	if a.chosen != 1 || a.shown[a.chosen].ID != a.lastGame {
		t.Errorf("cursor is %d (%+v), want the card last taken", a.chosen, a.shown[a.chosen])
	}
}

// TestChangingCoreKeepsCursor: correcting a card's core from its right-click
// menu rebuilds the body, and the cursor has to stay on that card instead of
// falling back to the first one.
func TestChangingCoreKeepsCursor(t *testing.T) {
	a := testApp(threeMakers(), "arcade", "arc")
	want := a.shown[1].ID
	a.menuGame = want
	a.lastGame = want
	a.assign("core", "fbneo")
	a.runQueue()

	if got := a.shown[a.chosen].ID; got != want {
		t.Errorf("cursor sits on game %d, want %d", got, want)
	}
	if a.chosen == 0 {
		t.Error("the cursor went back to the first card")
	}
}

// TestRestoreViewLandsOnSavedPlace: the place written in config.json is read
// back on the next start — the same shelf, chip, card and scroll.
func TestRestoreViewLandsOnSavedPlace(t *testing.T) {
	l := threeMakers()
	a := &App{root: "root", status: "就绪", lib: l}
	a.cfg.View = &viewState{
		Group: "arcade", Axis: "maker", Platform: "arc", Menu: "CAPCOM", Last: 3,
		Places: map[string]place{},
	}
	k := "arcade\x1fmaker\x1farc\x1fCAPCOM\x1f"
	a.cfg.View.Places[k] = place{Game: 1, Off: 40}

	a.restoreView()
	if a.group != "arcade" || a.axis != "maker" || a.menu != "CAPCOM" {
		t.Fatalf("restored %q/%q/%q, want arcade/maker/CAPCOM", a.group, a.axis, a.menu)
	}
	a.layout(1500)
	// CAPCOM's two cards are one line under the bar, and the list was 40 DIPs
	// past that line's top.
	if a.scroll.Y != topGap+headH+10+40 {
		t.Errorf("opened at %v, want %v", a.scroll.Y, topGap+headH+10+40)
	}
	if a.chosen >= len(a.shown) || a.shown[a.chosen].ID != 3 {
		t.Errorf("cursor on %+v, want game 3", a.shown[a.chosen])
	}
}
