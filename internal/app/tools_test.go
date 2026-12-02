package app

import (
	"testing"

	"github.com/R19988088/GameRoom/internal/core"
	"github.com/R19988088/GameRoom/internal/library"
	"github.com/egoist/mygo/ui"
)

// The tools panel's first shelf: one button, inside the glass, with the game
// it will write a cover for named above it.
func TestToolsPanelDraws(t *testing.T) {
	a := &App{
		core:       &core.Session{},
		playerGame: library.Game{ID: 7, Title: "恶魔战士 3"},
	}
	tt := ui.NewTester(func(c *ui.Context) { a.toolsPanel(c, &a.theme) }, 1280, 800)
	tt.Frame()

	title, ok := tt.Find("工具")
	if !ok {
		t.Fatalf("the panel's title is missing")
	}
	button, ok := tt.Find("保存为封面")
	if !ok {
		t.Fatalf("the panel has no 保存为封面")
	}
	if edge := float32(1280 - edgeInset - toolsPanelPad); button.X+button.W > edge {
		t.Fatalf("the button ends at %.0f, past the panel's own edge at %.0f", button.X+button.W, edge)
	}
	if title.X < float32(1280-edgeInset-toolsPanelW) {
		t.Fatalf("the title starts at %.0f, left of the panel at %d", title.X, 1280-edgeInset-toolsPanelW)
	}
}

// A game with a PNG cover keeps that file; a game without one gets the place
// the cover fetcher would write, named after the rom.
func TestCoverPathFor(t *testing.T) {
	a := &App{root: t.TempDir()}
	g := library.Game{PlatformKey: "arc", RomPath: "arc/CAPCOM/VAMPIRE SAVIOR/vsav2arj.zip", Cover: "covers/arc/vsav2arj.png"}
	rel, abs := a.coverPathFor(g)
	if rel != "covers/arc/vsav2arj.png" {
		t.Fatalf("kept cover is %s", rel)
	}
	if abs == "" || abs[len(abs)-4:] != ".png" {
		t.Fatalf("cover path is %s", abs)
	}

	g.Cover = ""
	rel, _ = a.coverPathFor(g)
	if rel != "covers/arc/vsav2arj.png" {
		t.Fatalf("new cover is %s", rel)
	}
}
