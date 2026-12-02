package app

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/R19988088/GameRoom/internal/library"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
)

const (
	toolsButtonWidth = 78
	toolsPanelW      = 320
	toolsPanelPad    = 16
)

// toolsButton is the pill beside the save panel's: the way into the small
// shelf of things done to the running game. It only appears for a game this
// process is stepping, because the tools work on the core's own frame.
func (a *App) toolsButton(c *ui.Context, t *ui.Theme) {
	if a.core == nil {
		return
	}
	b := ui.ButtonBase(c).Width(toolsButtonWidth).Height(backButtonSize).Center().
		Radius(backButtonSize/2).
		Material(glass.Glass{Clarity: 0.5, Tint: ui.Hex("#0d0f168f")}).
		Border(1, ui.Hex("#ffffff1f"))
	if a.toolsOpen {
		b.Background(ui.Hex("#e8763a2e")).Border(1, ui.Hex("#e8763a66"))
	} else if b.Hovered() {
		b.Background(ui.Hex("#ffffff1f")).Border(1, ui.Hex("#ffffff4d"))
	}
	b.Children(func() {
		ui.Text(c, "工具").FontSize(12).FontWeight(600).TextColor(t.Text.Alpha(0.9)).SingleLine()
	})
	if b.Clicked() {
		a.win.Update(a.toggleTools)
	}
}

// toggleTools opens or closes the tools panel. Opening it closes every other
// panel: the save panel pauses the game, and a tool that reads the current
// frame must not be opened over a paused one by accident.
func (a *App) toggleTools() {
	open := !a.toolsOpen
	if open && a.savesOpen {
		a.closeSaves()
	}
	a.toolsOpen = open
	a.filtersOpen, a.padsOpen, a.savesOpen, a.cap = false, false, false, ""
	a.toolNote = ""
	a.escTools = heldVKs()[0x1B]
}

// toolTick closes the panel on Escape, the way the other panels do.
func (a *App) toolTick() {
	keys := heldVKs()
	if keys[0x1B] && !a.escTools {
		a.win.Update(a.toggleTools)
	}
	a.escTools = keys[0x1B]
}

// toolsPanel is the shelf itself. It has one row for now: 保存为封面 writes the
// frame the core is showing at this moment into the running game's cover, and
// says so underneath. The picture comes from the core's own frame, never from
// the window: the CRT chain, the bezel and 补帧 are the app's, not the game's.
func (a *App) toolsPanel(c *ui.Context, t *ui.Theme) {
	if a.core == nil {
		return
	}
	ui.Box(c).Absolute().Left(0).Right(0).Top(0).Bottom(0).Children(func() {
		col := ui.Column(c).Absolute().Right(edgeInset).Top(edgeInset).Width(toolsPanelW).
			Padding(toolsPanelPad).Radius(18).Gap(12).
			Material(glass.Glass{Clarity: 0.62, Tint: ui.Hex("#14161ee6")}).
			Border(1, ui.Hex("#ffffff1f")).
			Shadow(0, 26, 60, 0, ui.Hex("#000000cc"))
		col.Children(func() {
			ui.Row(c).Height(26).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Width(26)
				ui.Box(c).Grow(1).Center().Children(func() {
					ui.Text(c, "工具").FontSize(12).FontWeight(700).
						TextColor(t.Text.Alpha(0.92)).SingleLine()
				})
				close := ui.ButtonBase(c).Width(26).Height(26).Radius(13).Center().
					Background(ui.Hex("#ffffff14"))
				close.Children(func() {
					ui.Text(c, "✕").FontSize(12).TextColor(t.TextMuted)
				})
				if close.Clicked() {
					a.win.Update(a.toggleTools)
				}
			})
			ui.Text(c, "当前游戏："+a.playerGame.Title).FontSize(10.5).
				TextColor(t.TextMuted.Alpha(0.8)).SingleLine()
			button := ui.ButtonBase(c).Width(toolsPanelW-toolsPanelPad*2).Height(36).
				Radius(18).Center().
				Material(glass.Glass{Clarity: 0.7, Tint: ui.Hex("#e8763a33")}).
				Border(1, ui.Hex("#e8763a66"))
			if button.Hovered() {
				button.Background(ui.Hex("#e8763a45")).Border(1, ui.Hex("#e8763aa6"))
			}
			button.Children(func() {
				ui.Text(c, "保存为封面").FontSize(12).FontWeight(600).
					TextColor(t.Text.Alpha(0.92)).SingleLine()
			})
			if button.Clicked() {
				a.win.Update(a.saveFrameAsCover)
			}
			ui.Text(c, "取核心原始帧，不含滤镜").FontSize(9.5).
				TextColor(t.TextMuted.Alpha(0.7)).SingleLine()
			if a.toolNote != "" {
				ui.Text(c, a.toolNote).FontSize(10).TextColor(t.TextMuted.Alpha(0.85)).SingleLine()
			}
		})
	})
}

// saveFrameAsCover writes the core's current frame into the running game's
// cover. The frame is a copy taken under the core's own lock, after the spin
// the core asked for and before any look this app draws over it: no CRT
// shader, no bezel, no frame blending.
func (a *App) saveFrameAsCover() {
	if a.core == nil || a.playerGame.ID == 0 {
		a.toolNote = "没有正在运行的游戏"
		return
	}
	img := a.core.Snapshot()
	if img == nil {
		a.toolNote = "核心还没有画出画面"
		return
	}
	rel, abs := a.coverPathFor(a.playerGame)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		a.toolNote = "封面编码失败：" + err.Error()
		return
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		a.toolNote = "封面目录无法创建：" + err.Error()
		return
	}
	if err := os.WriteFile(abs, buf.Bytes(), 0o644); err != nil {
		a.toolNote = "封面写入失败：" + err.Error()
		return
	}
	if a.db != nil {
		if err := library.SetCover(a.db, a.playerGame.ID, rel); err != nil {
			a.toolNote = "封面已写入，但库没有记住：" + err.Error()
			return
		}
	}
	a.rememberCover(a.playerGame.ID, rel)
	a.imgMu.Lock()
	delete(a.covers, abs)
	delete(a.pending, abs)
	a.imgMu.Unlock()
	a.countMissing()
	a.toolNote = "已保存为封面"
}

// coverPathFor is where a game's cover goes: the file the library already
// points at when it is a PNG, otherwise covers/<platform>/<rom>.png, the same
// place the cover fetcher writes.
func (a *App) coverPathFor(g library.Game) (rel, abs string) {
	rel = g.Cover
	if rel == "" || !strings.EqualFold(extOf(rel), ".png") {
		rom := romStem(g.RomPath)
		if rom == "" {
			rom = fmt.Sprintf("game-%d", g.ID)
		}
		platform := g.PlatformKey
		if platform == "" {
			platform = "arc"
		}
		rel = path.Join("covers", platform, rom+".png")
	}
	return rel, a.coverAbs(rel)
}

// rememberCover puts the new cover in front of the grid at once: the player's
// own copy, the library row behind the grid, and the card already cut from it.
// The picture cache for the path is dropped by the caller, so the new file is
// decoded the next time the card is drawn.
func (a *App) rememberCover(id int, rel string) {
	a.playerGame.Cover = rel
	if a.lib != nil {
		for i := range a.lib.Games {
			if a.lib.Games[i].ID == id {
				a.lib.Games[i].Cover = rel
				break
			}
		}
	}
	for i := range a.shown {
		if a.shown[i].ID == id {
			a.shown[i].Cover = rel
			break
		}
	}
}
