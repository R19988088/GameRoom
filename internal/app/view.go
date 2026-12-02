package app

import (
	"fmt"
	"image"
	"image/draw"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/R19988088/GameRoom/internal/core"
	"github.com/R19988088/GameRoom/internal/library"
)

// view draws the window each frame: covers fill the window and scroll under
// the floating bar, the platform's menus float below it, and the bar itself
// is a plate of glass the covers show through.
func (a *App) view(c *ui.Context) {
	// The core thread needs the window handle to map the pointer; the window
	// itself answers that question only on this thread.
	if a.win != nil {
		a.hwnd.Store(a.win.NativeHandle())
	}
	// What the last frame's menu clicks queued runs first, so this frame's
	// lines are cut from the games as they are now.
	a.runQueue()
	c.SetTheme(&a.theme)
	t := &a.theme
	c.Root().Background(t.Background)

	// A game on screen owns the window: its picture and the two controls are
	// drawn here, in this page, with nothing of the library left showing.
	if a.core != nil || a.player != nil {
		a.playerView(c, t)
		return
	}

	ui.Box(c).Fill().Children(func() {
		if a.lib == nil {
			a.message(c, t, "没有数据", a.status)
			return
		}
		// Drawn first, so covers pass under the capsules floating above them.
		a.body(c, t)
		a.statusBar(c, t)
		// Drawn last: the capsules float over the covers, glassy enough to
		// see them behind.
		a.toolbar(c, t)
	})
	// After the frame is built the list is where the player left it; a place
	// that has stopped moving is written to config.json for the next start.
	a.noteScroll()
}

// playerView draws the window over a running game: the game's picture fills it,
// and a way out and the filter picker float in its corners. Nothing else is
// drawn — no strip above the picture and no title inside it, because the window
// is the game's window and the title bar already carries its name.
func (a *App) playerView(c *ui.Context, t *ui.Theme) {
	a.pumpCore()
	a.pushPad()
	a.padTick()
	if a.savesOpen {
		a.saveTick()
	}
	if a.toolsOpen {
		a.toolTick()
	}
	w, h := c.Size()
	ui.Box(c).Fill().Background(ui.Hex("#000000")).Children(func() {
		a.gamePicture(c, w, h)
		a.floatControls(c, t)
		if a.filtersOpen {
			a.filterPanel(c, t)
		}
		if a.padsOpen {
			a.padPanel(c, t)
		}
		if a.savesOpen {
			a.savePanel(c, t)
		}
		if a.toolsOpen {
			a.toolsPanel(c, t)
		}
	})
}

// pumpCore hands the newest picture the core drew to the bitmap the page shows.
// The frame is kept at its own size, the size the core drew it in: the tube's
// look is the GPU's job (crtEffect), which reads that bitmap as it is.
func (a *App) pumpCore() {
	if a.core == nil {
		return
	}
	f := a.core.Frame()
	if f == nil {
		return
	}
	n := a.core.Frames()
	now := time.Now()
	b := f.Bounds()
	if n != a.gameFrames || a.gameBmp == nil {
		a.interpTick(now, true)
		a.interpKeep(true)
		if a.gameImg == nil || a.gameImg.Bounds().Size() != b.Size() {
			a.gameImg = image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		}
		draw.Draw(a.gameImg, a.gameImg.Bounds(), f, b.Min, draw.Src)
		if a.gameBmp == nil {
			a.gameBmp = ui.NewBitmap(a.gameImg).Pixelated()
		} else {
			a.gameBmp.Update(a.gameImg)
		}
		a.gameFrames = n
		a.frameW, a.frameH = b.Dx(), b.Dy()
		a.interpKeep(false)
		return
	}
	// This page has no new picture: the core is slower than the window. With
	// 补帧到60 on it is filled with the frame between the last two, so a 30 fps
	// game steps twice as often instead of holding the same picture for two
	// pages.
	a.interpTick(now, false)
	if a.interpWeight() {
		a.interpBlend()
	}
}

// gamePicture draws the game at the shape its platform's glass was: the picture
// fills the largest box of that shape in the middle of the window, with black
// left around it. A CPS 384×224 board is drawn on a 4:3 glass, as it was made
// to be, rather than stretched to its pixels' shape — the pixels there are
// wider than they are tall, so the image is stretched into the box (FillBox),
// not kept at its own frame's shape.
func (a *App) gamePicture(c *ui.Context, w, h float32) {
	if a.gameBmp == nil {
		return
	}
	// The pointer is mapped onto the picture's own shape, so the mouse pump on
	// the core thread reads the same ratio this frame draws with.
	a.mouseRatio.Store(math.Float32bits(a.pictureRatio()))
	// The glass owns the whole window: the picture sits inside it at PIC_SIZE and
	// the bezel reflects the picture out to the window's own edges, in the same
	// page as the game. The chain runs as pass 30/32 → 33 → 34 → 35 → 36 → 37
	// → 38 over six canvases; if it cannot compile the single pass draws the
	// tube alone, centred on the platform's picture shape. The choice is made
	// here, before the page is built: a painter's draw runs at paint time, so its
	// outcome cannot decide what this frame contains.
	if a.glassReady() && a.glassShaders() != nil {
		ui.Box(c).Absolute().Left(0).Top(0).Width(w).Height(h).Draw(func(p *ui.Painter, r ui.Rect) {
			a.paintGlass(p, w, h)
		})
		return
	}
	if a.phosV2Ready() {
		// 脑浆油条v2 is its preset's five passes, so it needs canvases of its own
		// between them: the picture at the core's size, the lines at the window's,
		// the diffusion pair at 320×240, and PP-reflex over the window at the end.
		ui.Box(c).Absolute().Left(0).Top(0).Width(w).Height(h).Draw(func(p *ui.Painter, r ui.Rect) {
			a.paintPhosV2(p, w, h)
		})
		return
	}
	fx, ok := a.crtEffect(w, h)
	px, py, pw, ph := float32(0), float32(0), w, h
	if !ok {
		ratio := a.pictureRatio()
		if ratio <= 0 {
			return
		}
		pw, ph = w, w/ratio
		if ph > h {
			ph, pw = h, h*ratio
		}
		px, py = (w-pw)/2, (h-ph)/2
	}
	ui.Box(c).Absolute().Left(px).Top(py).Width(pw).Height(ph).Children(func() {
		pic := ui.Box(c).Absolute().Left(0).Top(0).Width(pw).Height(ph).Background(ui.Hex("#000000")).Children(func() {
			ui.Image(c, a.gameBmp).Absolute().Left(0).Top(0).Width(pw).Height(ph).Fit(ui.FillBox)
		})
		if ok {
			pic.Effect(fx)
		}
	})
}

// floatControls are the pills that hover over the game's corners, in the strip
// the player's overlay window covers.
func (a *App) floatControls(c *ui.Context, t *ui.Theme) {
	ui.Row(c).Absolute().Left(edgeInset).Right(edgeInset).Top(edgeInset).Height(backButtonSize).Gap(8).Children(func() {
		a.backButton(c, t)
		ui.Box(c).Grow(1)
		a.toolsButton(c, t)
		a.saveButton(c, t)
		a.controllerButton(c, t)
		a.filterButton(c, t)
	})
}

// The player's controls: a round way out, a pill for the pad the game reads,
// a pill for the look, and the strip their window is, tall enough for both and
// for the glass to breathe.
const (
	backButtonSize        = 34
	filterButtonWidth     = 104
	controllerButtonWidth = 118
	playerButtonsHeight   = 12 + backButtonSize + 12
)

// playAreaTop is the first DIP of the screen. The game owns the whole client
// area now, so nothing is kept clear above it.
const playAreaTop = 0

// edgeInset was the margin the player used to leave between the game and the
// window's sides; the game fills the window now, so the margin only remains for
// the controls that float over it.
const edgeInset = 16

// backButton leaves the game: the round arrow in the corner, glassy until the
// pointer touches it. It lives in the player's own overlay window, so its click
// is handed to the app's window before anything is touched.
func (a *App) backButton(c *ui.Context, t *ui.Theme) {
	b := ui.ButtonBase(c).Width(backButtonSize).Height(backButtonSize).Radius(backButtonSize/2).Center().
		Material(glass.Glass{Clarity: 0.5, Tint: ui.Hex("#0d0f168f")}).
		Border(1, ui.Hex("#ffffff1f"))
	if b.Hovered() {
		b.Background(ui.Hex("#ffffff1f")).Border(1, ui.Hex("#ffffff4d"))
	}
	b.Children(func() {
		ui.Text(c, "←").FontSize(15).FontWeight(600).TextColor(t.Text.Alpha(0.9))
	})
	if b.Clicked() {
		a.win.Update(func() { a.stopPlayer() })
	}
	// Escape leaves the game from the keyboard — but while a panel is open it
	// belongs to the panel, which closes on it, so the button stays quiet.
	// A keyboard machine (DOS / PC-98) is the exception: Escape is an ordinary
	// key there, the one every game's own menu hangs on, so it must reach the
	// guest instead of closing the player. Leave with the arrow in that case.
	if a.padLive != "" && !a.filtersOpen && !a.padsOpen && !a.savesOpen && !a.toolsOpen {
		b.Shortcut(0, ui.KeyEscape)
	}
}

// toolbar is the top row: one shelf picker, the shelf's chips, and the
// search — three flat pills in a line. There is no plate of glass holding the
// chips: each pill keeps its own single layer, so nothing is nested, and the
// covers pass between them.
func (a *App) toolbar(c *ui.Context, t *ui.Theme) {
	ui.Row(c).Absolute().Left(20).Top(14).Right(20).Height(46).Gap(10).
		AlignItems(ui.Center).Children(func() {
		a.shelfSwitch(c, t)
		// A scrolling strip, not a container: it has no glass of its own, so
		// the chips are the only thing on it.
		ui.ScrollHorizontal(c).Grow(1).MinWidth(0).Height(46).ClipX().Children(func() {
			ui.Row(c).Height(46).Gap(8).AlignItems(ui.Center).Children(func() {
				a.contentRow(c, t)
			})
		})
	})
	// The refresh pill and the search belong together: they are what asks the
	// shelf what it holds, so they sit as one pair at the bar's right end
	// instead of among the chips. They are their own layer so a long strip of
	// chips cannot push them past the window edge.
	ui.Row(c).Absolute().Right(20).Top(14).Height(46).Gap(6).
		AlignItems(ui.Center).Children(func() {
		a.modePill(c, t)
		a.refreshPill(c, t)
		a.searchField(c, t)
	})
}

// modePill switches which picture a DOS&PC98 card shows: the game's box cover,
// or its 640×400 title screen. It is one more short pill at the right end of
// the bar, and its own label says which picture the shelf is showing now. Only
// the SimUI shelf has two pictures; on every other shelf the pill is not drawn.
func (a *App) modePill(c *ui.Context, t *ui.Theme) {
	if a.lib == nil || !a.simuiShelf() {
		return
	}
	label, glyph := "封面", "▥"
	if a.shelfMode() == viewShot {
		label, glyph = "标题", "▤"
	}
	p := a.chipBase(c, 32, false).PaddingX(11)
	if p.Hovered() {
		p.Border(1, ui.Hex("#ffffff4d"))
	}
	p.Children(func() {
		ui.Text(c, glyph).FontSize(11).TextColor(t.TextMuted.Alpha(0.8))
		ui.Text(c, label).FontSize(12).FontWeight(500).TextColor(t.TextMuted).SingleLine()
	})
	p.Label("切换封面 / 标题画面")
	if p.Clicked() {
		a.toggleMode()
	}
}

func (a *App) refreshPill(c *ui.Context, t *ui.Theme) {
	p := a.chipBase(c, 32, false).PaddingX(11)
	if p.Hovered() {
		p.Border(1, ui.Hex("#ffffff4d"))
	}
	p.Children(func() {
		ui.Text(c, "刷新").FontSize(12).FontWeight(500).TextColor(t.TextMuted).SingleLine()
	})
	p.Label("刷新列表")
	if p.Clicked() && !a.rescanning {
		// The folder walk can take seconds on a big tree; keep it off the
		// frame thread so the shelf still scrolls while it runs. The list is
		// reread on the UI thread when the walk is done.
		a.rescanning = true
		a.status = "正在刷新…"
		// Where the shelf stands when the button is pressed is where it must
		// come back to, even if the walk takes seconds and the player scrolls
		// while it runs.
		a.rememberPlace()
		work := func() {
			n, err := 0, error(nil)
			t0 := time.Now()
			if a.db != nil {
				n, err = library.Rescan(a.db, a.root)
			}
			rescan := time.Since(t0)
			a.postUI(func() {
				a.reload()
				a.rescanning = false
				core.Log("刷新列表：扫描 %dms，重读 %dms，新增 %d", rescan.Milliseconds(), time.Since(t0).Milliseconds()-rescan.Milliseconds(), n)
				switch {
				case err != nil:
					a.status = "扫描 rom 失败：" + err.Error()
				case n > 0:
					a.status = fmt.Sprintf("刷新完成：新增 %d 个", n)
				default:
					// reload leaves a read error in the status; only a clean reread
					// says there was nothing new.
					if !strings.HasPrefix(a.status, "读库失败") {
						a.status = "刷新完成：没有新文件"
					}
				}
			})
		}
		if a.win == nil {
			work()
		} else {
			go work()
		}
	}
}

// glass is one pill of the top row: a plate of glass the covers show through,
// blurred once — the chips are not put inside another one.
func (a *App) glass(el ui.Element) ui.Element {
	return el.Radius(14).
		Material(glass.Glass{Clarity: 0.5, Tint: ui.Hex("#0d0f168f")}).
		Border(1, ui.Hex("#ffffff1f")).
		Shadow(0, 10, 26, 0, ui.Hex("#00000099"))
}

// shelfSwitch is the left pill: the shelf shown, with its menu listing all
// five. It is the same short pill as the bar's chips, so the row has one shape.
func (a *App) shelfSwitch(c *ui.Context, t *ui.Theme) {
	name, count := "街机", 0
	for _, g := range library.Groups {
		if g.Key == a.group {
			name = g.Name
		}
	}
	if a.lib != nil {
		count = a.lib.GameCountOf(a.group)
	}

	anchor := a.chipBase(c, 32, false)
	anchor.PaddingX(14)
	if anchor.Hovered() {
		anchor.Border(1, ui.Hex("#ffffff4d"))
	}
	anchor.Children(func() {
		ui.Text(c, name).FontSize(12).FontWeight(600).TextColor(t.Text).SingleLine()
		if count > 0 {
			ui.Text(c, fmt.Sprint(count)).FontSize(10).TextColor(t.TextMuted.Alpha(0.75))
		}
		ui.Text(c, "▾").FontSize(10).TextColor(t.TextMuted.Alpha(0.85))
	})
	if anchor.Clicked() {
		a.shelfOpen = !a.shelfOpen
		a.moreOpen = false
	}

	ui.PopoverBase(c, anchor, &a.shelfOpen, func(panel ui.Element) {
		panel.Width(228).Padding(7).Radius(16).
			Background(ui.Hex("#17181ff5")).
			Border(1, ui.Hex("#ffffff1f")).
			Shadow(0, 22, 48, 0, ui.Hex("#000000b8"))
		panel.Children(func() {
			ui.Column(c).Gap(2).Children(func() {
				for _, g := range library.Groups {
					g := g
					n := 0
					if a.lib != nil {
						n = a.lib.GameCountOf(g.Key)
					}
					chosen := g.Key == a.group
					row := ui.ButtonBase(c).Height(38).PaddingX(11).Radius(10).
						AlignItems(ui.Center).Gap(8)
					if chosen {
						row.Background(ui.Hex("#e8763a1f"))
					} else if row.Hovered() {
						row.Background(ui.Hex("#ffffff12"))
					}
					row.Children(func() {
						color := t.TextMuted
						if chosen {
							color = t.Accent
						}
						ui.Text(c, g.Name).FontSize(12.5).FontWeight(600).
							TextColor(color).SingleLine().Grow(1)
						ui.Text(c, fmt.Sprint(n)).FontSize(10).
							TextColor(t.TextMuted.Alpha(0.7))
					})
					if row.Clicked() {
						a.shelfOpen = false
						a.chooseGroup(g.Key)
					}
				}
			})
		})
	})
}

// contentRow fills the middle of the bar: first the switch that decides how
// the shelf files its games, then that standard's values — the platforms on
// the 机种 axis, the chips otherwise.
func (a *App) contentRow(c *ui.Context, t *ui.Theme) {
	if a.lib == nil {
		return
	}
	if axes := a.axes(); len(axes) > 1 {
		a.axisSwitch(c, t)
		ui.Box(c).Width(1).Height(16).Background(ui.Hex("#ffffff2e"))
	}

	// On the 机种 axis the machines are either the shelf's platforms (家用机,
	// PC: one platform per machine) or, when a platform runs several systems
	// (掌机: GBA / PSP / NGP), the chips built from the cores. The split says
	// which: splitGroup leaves no menus when the machine is the platform.
	machine := a.axis == library.AxisMachine || a.axis == ""
	platforms := machine && len(a.chips) == 0
	if platforms && len(a.topPlatforms(5)) < 2 {
		return
	}

	// 收藏 stands before the five, on this shelf only.
	if a.favTotal > 0 || a.special == specialFav {
		a.chip(c, t, "收藏", a.favTotal, a.special == specialFav, func() {
			a.chooseSpecial(specialFav)
		})
	}
	// 全部 is the way back from a value on the axis. A shelf whose machine is
	// its platform has no such value — the chips below are the machines — so
	// there it is only drawn while 收藏 or 其他 is showing, as the way back.
	if !platforms || a.special != "" {
		count := a.shelfTotal
		if platforms {
			count = a.platformTotal
		}
		a.chip(c, t, "全部", count, a.special == "" && a.menu == "", func() { a.chooseMenu("") })
	}

	// 其他's own page lists no single category on top: the body's headers say
	// which machine (or board) each run of cards belongs to.
	if a.special != specialOther {
		if platforms {
			for _, p := range a.topPlatforms(5) {
				p := p
				a.chip(c, t, p.Name, a.counts[p.Key], p.Key == a.platform, func() {
					a.choosePlatform(p.Key)
				})
			}
		} else {
			for _, m := range a.topChips() {
				m := m
				a.chip(c, t, m.Name, m.Count, a.menu == m.Name, func() { a.chooseMenu(m.Name) })
			}
		}
	}
	a.otherChip(c, t)
}

// otherChip is 其他: the categories the bar's five had no room for. It only
// appears when there is something in it, and on its own page it is the chip
// that is lit.
func (a *App) otherChip(c *ui.Context, t *ui.Theme) {
	if a.otherTotal <= 0 && a.special != specialOther {
		return
	}
	a.chip(c, t, "其他", a.otherTotal, a.special == specialOther, func() {
		a.chooseSpecial(specialOther)
	})
}

// axisSwitch is the little pill at the left of the middle section: it names
// the standard the shelf is filed by and, clicked, moves to the next one
// (街机 基板 ⇄ 厂商，家用机 机种 ⇄ 厂商).
func (a *App) axisSwitch(c *ui.Context, t *ui.Theme) {
	p := a.chipBase(c, 32, false)
	p.Children(func() {
		ui.Text(c, "⇄").FontSize(11).TextColor(t.TextMuted.Alpha(0.8))
		ui.Text(c, library.AxisName(a.axis)).FontSize(12).FontWeight(600).
			TextColor(t.Text).SingleLine()
	})
	if p.Hovered() {
		p.Border(1, ui.Hex("#ffffff4d"))
	}
	if p.Clicked() {
		a.nextAxis()
	}
}

// topPlatforms is the shelf's platforms by game count, at most n of them.
// The chosen platform is always one of them, even when it is not busy:
// otherwise the bar would show no chip for the games below it.
func (a *App) topPlatforms(n int) []library.Platform {
	if a.lib == nil {
		return nil
	}
	ps := a.lib.PlatformsOf(a.group)
	sort.SliceStable(ps, func(i, j int) bool {
		if a.counts[ps[i].Key] != a.counts[ps[j].Key] {
			return a.counts[ps[i].Key] > a.counts[ps[j].Key]
		}
		return ps[i].Sort < ps[j].Sort
	})
	if len(ps) <= n {
		return ps
	}
	top := append([]library.Platform{}, ps[:n]...)
	inside := false
	for _, p := range top {
		if p.Key == a.platform {
			inside = true
		}
	}
	if !inside && a.platform != "" {
		for _, p := range ps {
			if p.Key == a.platform {
				top[n-1] = p
				break
			}
		}
	}
	return top
}

// restPlatforms are the ones 其他 holds: everything the bar's five chips left
// out.
func (a *App) restPlatforms(n int) []library.Platform {
	top := a.topPlatforms(n)
	shown := map[string]bool{}
	for _, p := range top {
		shown[p.Key] = true
	}
	var rest []library.Platform
	for _, p := range a.lib.PlatformsOf(a.group) {
		if !shown[p.Key] {
			rest = append(rest, p)
		}
	}
	return rest
}

// searchField is the right pill: the same short pill as the chips, with the
// field sitting directly on its one plate of glass.
func (a *App) searchField(c *ui.Context, t *ui.Theme) {
	plate := a.chipBase(c, 32, false)
	plate.Width(248).PaddingX(11)
	plate.Children(func() {
		in := ui.TextInputBase(c.Key("search"), &a.query).Fill().FontSize(12).
			TextColor(t.Text).Placeholder("搜索中/日/英文名或 rom 名").Label("搜索游戏名").
			PlaceholderColor(t.TextMuted.Alpha(0.65))
		if in.Changed() {
			a.refilter()
		}
	})
}

// chip is one pill on the bar: a platform or a value of the axis. It carries
// its own flat background and its own shadow — it is never put inside another
// pill.
func (a *App) chip(c *ui.Context, t *ui.Theme, name string, count int, chosen bool, run func()) {
	p := a.chipBase(c, 32, chosen)
	if !chosen && p.Hovered() {
		p.Border(1, ui.Hex("#ffffff4d"))
	}
	weight := 500
	if chosen {
		weight = 600
	}
	text := t.TextMuted
	if chosen {
		text = t.Text
	}
	p.Children(func() {
		ui.Text(c, name).FontSize(12).FontWeight(weight).TextColor(text).SingleLine()
		if count > 0 {
			ui.Text(c, fmt.Sprint(count)).FontSize(10).TextColor(t.TextMuted.Alpha(0.7))
		}
	})
	if p.Clicked() {
		run()
	}
}

// chipBase is the one look the bar's small pills share: glass, so the covers
// passing behind them blur; a darker tint when the pill is chosen.
func (a *App) chipBase(c *ui.Context, height float32, chosen bool) ui.Element {
	bg, border := ui.Hex("#0d0f16a6"), ui.Hex("#ffffff24")
	if chosen {
		bg, border = ui.Hex("#e8763a3b"), ui.Hex("#e8763aa6")
	}
	return ui.ButtonBase(c).Height(height).PaddingX(13).Radius(16).
		AlignItems(ui.Center).Gap(7).
		Material(glass.Glass{Clarity: 0.45, Tint: bg}).
		Border(1, border).
		Shadow(0, 8, 20, 0, ui.Hex("#00000066"))
}

// The body's measurements, in DIPs. The gap at the top is the cards' first
// line: it scrolls away with them, so a shelf at rest starts under the bar
// and a scrolled one runs up behind it.
const (
	cardH      = 192
	cardCoverH = 128
	cardStripH = 26
	cardMin    = 200
	cardGap    = 8
	// DOS&PC98 draw at two sizes, one per picture: SimUI's box cover is
	// portrait (0.72, the shape every box in that set has), its title screen
	// 640×400 and landscape. Whichever mode is on decides the card's shape, and
	// a shelf of eighty games still reads at a glance.
	// This is the DOS shelf's own sizing; every other shelf keeps the fixed
	// five-day measurements above.
	simuiMin          = 120
	simuiCoverMin     = 120
	simuiMaxCols      = 12
	simuiCoverMaxCols = 8
	simuiGap          = 6
	simuiStripH       = 18
	headH             = 30
	secGap            = 18
	topGap            = 74
)

// The two pictures a DOS&PC98 card can show, kept per shelf in config.json: 封面
// is the box the game shipped in, 标题 is its 640×400 title screen. A shelf with
// no entry — every shelf the first time — opens on the box covers, the way SimUI
// drew that shelf. Every other shelf has one picture only and no switch.
const (
	viewCover = "cover"
	viewShot  = "shot"
)

// shelfMode is the picture the shelf on screen is showing now.
func (a *App) shelfMode() string {
	if a.simuiShelf() && a.cfg.View != nil && a.cfg.View.Modes != nil {
		// "title" was the first name of this mode; a config written then still
		// means the title screen.
		if m := a.cfg.View.Modes[a.group]; m == viewShot || m == "title" {
			return viewShot
		}
	}
	return viewCover
}

// simuiShelf reports whether this shelf is the one SimUI kept two pictures for:
// DOS and PC98, whose cards can show either the game's box or its title screen.
func (a *App) simuiShelf() bool {
	if a.lib == nil {
		return a.group == library.DOSGroup
	}
	for _, p := range a.lib.PlatformsOf(a.group) {
		if p.Group == library.DOSGroup {
			return true
		}
	}
	return false
}

// setMode writes one shelf's display into config.json's view block, making the
// block the first time anything is kept.
func (a *App) setMode(mode string) {
	if a.cfg.View == nil {
		a.cfg.View = &viewState{}
	}
	if a.cfg.View.Modes == nil {
		a.cfg.View.Modes = map[string]string{}
	}
	a.cfg.View.Modes[a.group] = mode
}

// toggleMode is the pill's click: the shelf flips between the game's box
// covers and its title screens, keeping the card that was chosen and the place
// it was read at.
func (a *App) toggleMode() {
	a.rememberPlace()
	if a.shelfMode() == viewShot {
		a.setMode(viewCover)
		a.status = "显示：封面"
	} else {
		a.setMode(viewShot)
		a.status = "显示：标题画面"
	}
	a.stale = true
	a.refilter()
	a.restorePlace()
	a.saveView()
}

// dipSize is the window's content size in DIPs, which is the unit every
// measurement in this file is written in. MyGo hands the frame's pixel size to
// the view; on a 175% screen that is 1.75 times the DIP width, and cutting the
// grid from it would put twice the cards in a row that fits.
func (a *App) dipSize(c *ui.Context) (float32, float32) {
	w, h := c.Size()
	if a.win == nil {
		return w, h
	}
	if s := uiScale(a.win.NativeHandle()); s > 1 {
		return w / s, h / s
	}
	return w, h
}

// body is the games that pass the platform, menu and search, filed in the
// sections the bar's standard makes them. It owns the window: the covers
// scroll up behind the floating bar and are clipped only at the window's own
// top, so nothing is cut in a band under the pills.
func (a *App) body(c *ui.Context, t *ui.Theme) {
	if len(a.shown) == 0 {
		a.message(c, t, "这里还没有游戏", "换个平台或分类，或检查 rom 目录")
		return
	}
	w, h := a.dipSize(c)
	if !a.simuiShelf() {
		// Every shelf but the DOS&PC98 one keeps the five-day layout: it cuts
		// the wall in the window's own pixels, so a 1696px window gets the
		// seven 200-DIP cards it always had, not three double-size ones. The
		// DOS shelf keeps DIPs because its box/title wall was sized in them.
		w, h = c.Size()
	}
	if a.layout(w) {
		a.stale = false
	}
	// A cover/title switch, a window resize or a narrower search can cut the
	// wall shorter than the place that was remembered for the old one. The
	// container clamps its own offset, but the body cuts the visible lines
	// from this field, so an offset past the new end would skip the last rows
	// and leave the bottom blank. Keep it in range here, before the cut.
	if maxY := max(0, a.contentH-(h-34)); a.scroll.Y > maxY {
		a.scroll.Y = maxY
	}

	// Only the lines the window can show (and a little beyond) are built: a
	// shelf of a thousand games keeps one screen of cards a frame.
	from, to := a.scroll.Y-300, a.scroll.Y+h+120
	view := ui.Scroll(c).Absolute().Left(26).Right(26).Top(0).Bottom(34).
		TrackScroll(&a.scroll)
	view.Children(func() {
		ui.Box(c).Height(a.contentH).Children(func() {
			for i := range a.lines {
				ln := &a.lines[i]
				if ln.top+a.tileH < from || ln.top > to {
					continue
				}
				if ln.head >= 0 {
					a.header(c, t, ln)
					continue
				}
				row := ui.Row(c).Absolute().Left(0).Right(0).Top(ln.top).
					Height(a.tileH).Gap(a.tileGap).AlignItems(ui.Stretch)
				row.Children(func() {
					for _, idx := range ln.games {
						a.card(c, t, idx)
					}
					// Empty places keep the last row's cards as wide as the
					// ones before them.
					for k := len(ln.games); k < a.cols; k++ {
						ui.Box(c).Grow(1).Basis(0)
					}
				})
			}
		})
	})
	if view.Shortcut(0, ui.KeyEnter) {
		a.launchChosen()
	}
}

// layout lays the body out for a window w DIPs wide, and reports whether it
// had to: a new width, or a new shelf, standard, search or display mode, cuts
// the lines again. The card measurements are part of the cut: a SimUI shelf's
// picture is as tall as its card is wide, so a window that stays at the same
// column count still gives its cards a new height.
func (a *App) layout(w float32) bool {
	mode := a.shelfMode()
	sim := a.simuiShelf()
	gap, minW, maxCols := float32(cardGap), float32(cardMin), 8
	if sim {
		gap, maxCols = simuiGap, simuiMaxCols
		// A box cover is portrait, so it gets its own column cap: the same
		// width as a title screen would make the wall too tall, and a cap of
		// twelve would shrink every box to a stamp.
		minW = simuiCoverMin
		if mode == viewShot {
			minW = simuiMin
		} else {
			maxCols = simuiCoverMaxCols
		}
	}
	cols := int((w - 52 + gap) / (minW + gap))
	cols = max(3, min(cols, maxCols))
	tileW := (w - 52 - gap*float32(cols-1)) / float32(cols)
	tileH, coverH := float32(cardH), float32(cardCoverH)
	if sim {
		if mode == viewShot {
			// A 640×400 title screen is 1.6 wide for its height.
			coverH = min(max(tileW*0.625, 64), 176)
		} else {
			// A box is 0.72, the shape every cover in SimUI's DOS&PC98 set has.
			coverH = min(max(tileW/0.72, 110), 300)
		}
		// The picture, its strip and the two little margins around them.
		tileH = 4 + coverH + 2 + simuiStripH + 4
	}
	if !a.stale && cols == a.cols && mode == a.layoutMode && w == a.layoutW && len(a.lines) > 0 {
		return false
	}
	a.cols = cols
	a.tileW, a.tileH, a.tileCoverH, a.tileGap = tileW, tileH, coverH, gap
	a.layoutW, a.layoutMode = w, mode
	a.lines = a.lines[:0]
	y := float32(topGap)
	for i := range a.sections {
		s := &a.sections[i]
		if s.name != "" {
			a.lines = append(a.lines, line{top: y, head: i})
			y += headH + 10
		}
		for k := s.from; k < s.from+s.count; k += cols {
			end := min(k+cols, s.from+s.count)
			games := make([]int, 0, end-k)
			for g := k; g < end; g++ {
				games = append(games, g)
			}
			a.lines = append(a.lines, line{top: y, head: -1, games: games})
			y += tileH + gap
		}
		if s.name != "" {
			y += secGap
		}
	}
	a.contentH = y + 24
	// A remembered chip's scroll can only be turned into pixels now that the
	// lines exist for this width.
	a.applyPendingPlace()
	return true
}

// header labels a section: the value its chip names, and how many games it
// holds. It is a label, not a button: it used to file the shelf by that value
// when clicked, and a click on it — anywhere along the strip, or on the words
// themselves — collapsed the shelf to that one group, which reads as the shelf
// leaving. The chip above already does that job, and does it visibly.
func (a *App) header(c *ui.Context, t *ui.Theme, ln *line) {
	s := a.sections[ln.head]
	if s.name == "" {
		return
	}
	ui.Row(c).Absolute().Left(4).Top(ln.top).Height(headH).
		Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, s.name).FontSize(13).FontWeight(700).
			TextColor(t.Text.Alpha(0.92)).SingleLine()
		ui.Text(c, fmt.Sprint(s.count)).FontSize(10.5).
			TextColor(t.TextMuted.Alpha(0.6))
	})
}

// rowHeight is the height of one row of the body: a card, whose height depends
// on which picture it shows. Before the first layout it is the cover card's own
// height.
func (a *App) rowHeight() float32 {
	if a.tileH > 0 {
		return a.tileH
	}
	return cardH
}

// of the cover's own colour. A click takes it, a double click plays it. When it
// is the chosen card, its two colours swap, the strip grows past the picture's
// edges and the picture lifts off the wall on a shadow: the one card being read
// is the one card that is not flat.
func (a *App) card(c *ui.Context, t *ui.Theme, idx int) {
	g := a.shown[idx]
	chosen := idx == a.chosen
	path := a.coverAbs(a.cardPicture(g))
	bmp := a.cover(path)
	bg, fg := a.stripInk(path, bmp != nil)
	if chosen {
		bg, fg = inverseInk(bg, fg)
	}

	b := ui.ButtonBase(c).Grow(1).Basis(0).Height(a.rowHeight()).Padding(4).Radius(12)
	if b.Hovered() {
		b.Background(ui.Hex("#ffffff0a"))
	}
	b.Children(func() {
		gap := float32(5)
		if a.simuiShelf() {
			gap = 2
		}
		ui.Column(c).Fill().Gap(gap).Children(func() {
			coverH := a.tileCoverH
			if coverH <= 0 {
				coverH = cardCoverH
			}
			// The bar is the picture's width, not the card's: a 4:3 cover in a
			// wide card is letterboxed, and a full-width bar under it reads as
			// text floating far from the picture. This is the title-width
			// correction, not a cover resize; the cover keeps the old 128 height.
			coverW := float32(0)
			if bmp != nil {
				if bw, bh := bmp.Size(); bh > 0 {
					coverW = coverH * float32(bw) / float32(bh)
				}
				if maxW := a.tileW - 8; maxW > 0 && coverW > maxW {
					coverW = maxW
				}
			}
			wrap := ui.Box(c).Height(coverH).Radius(10).
				Background(ui.Hex("#0b0b10"))
			if chosen {
				// The picture grows under the title instead of pushing the grid
				// around: a transform leaves the line's geometry alone.
				wrap.Scale(1.06, 1.06).TransformOrigin(0.5, 0.5).
					Shadow(0, 12, 30, 0, ui.Hex("#000000e6"))
			}
			wrap.Children(func() {
				cover := ui.Box(c).Fill().Radius(10).
					Background(ui.Hex("#0b0b10")).Center().Clip()
				cover.Children(func() {
					if bmp != nil {
						// Contain, not Cover: a flyer keeps its own shape
						// instead of being cropped to the card.
						ui.Image(c, bmp).Fill().Fit(ui.Contain).Radius(10)
					} else {
						ui.Text(c, initial(g.Title)).FontSize(30).FontWeight(700).
							TextColor(t.TextMuted.Alpha(0.35))
					}
				})
			})

			a.titleStrip(c, t, g, chosen, bg, fg, coverW)
			// The versions of this game hang under it: which dump plays, and
			// the button that opens the list. A SimUI card is too short for a
			// second row, so it carries the count on its strip instead.
			if !a.simuiShelf() {
				a.versionBar(c, t, g)
			}
		})
	})

	a.cardActions(c, t, b, g, idx)
}

// stripInk is the pair of colours a card's title strip wears: the cover's own
// dominant tone, and letters picked to read on it. Until the picture has been
// decoded the strip keeps a neutral dark; a game with no cover at all keeps a
// slightly lighter one, so the missing picture still has a title plate.
func (a *App) stripInk(path string, hasCover bool) (string, string) {
	if tone := a.tone(path); tone != "" {
		return inkOn(tone)
	}
	if hasCover {
		return "#15161d", "#ececf1"
	}
	return "#23242c", "#e7e7ec"
}

// titleStrip is the bar under a card's picture. It is the full width of the
// picture at rest, with its colour drawn a couple of DIPs in; chosen, the bar
// grows onto the picture's edges, taller, and takes the letters' colour while
// the letters take the bar's. Its own shadow lifts it off the page with the
// picture above.
func (a *App) titleStrip(c *ui.Context, t *ui.Theme, g library.Game, chosen bool, bg, fg string, width float32) {
	h := float32(cardStripH)
	if a.simuiShelf() {
		h = simuiStripH
	}
	left, right, top, bh := float32(2), float32(2), float32(2), h-4
	pad, starW := float32(7), float32(10)
	if a.simuiShelf() {
		// A SimUI card is short and its picture narrow: the strip gives the
		// name the space the star would otherwise take twice.
		pad, starW = 5, 8
	}
	if chosen {
		left, right, top, bh = -3, -3, -2, h+5
	}
	strip := ui.Box(c).Height(h)
	if width > 0 {
		// The bar hugs the picture; centered under a letterboxed cover so the
		// title starts where the picture starts, not at the card's edge.
		strip.Width(width).AlignSelf(ui.Center)
	}
	strip.Children(func() {
		bar := ui.Box(c).Absolute().Left(left).Right(right).Top(top).Height(bh).
			Radius(0, 0, 9, 9).Background(ui.Hex(bg)).
			Border(1, ui.Hex(fg).Alpha(0.16))
		if chosen {
			bar.Shadow(0, 8, 20, 0, ui.Hex("#000000cc"))
		}
		ui.Row(c).Absolute().Left(0).Right(0).Top(0).Height(h).
			PaddingX(pad).Gap(4).AlignItems(ui.Center).Children(func() {
			// 星在标题左边：没收藏也占同样宽的一个位子，收藏与否标题都对齐。
			star := ui.Box(c).Width(starW).Height(14).AlignItems(ui.Center)
			star.Children(func() {
				if g.Favorite {
					ui.Text(c, "★").FontSize(9).TextColor(ui.Hex(fg))
				}
			})
			title := ui.Text(c, g.Title).FontSize(12).FontWeight(500).
				TextColor(ui.Hex(fg)).SingleLine().Grow(1)
			if a.simuiShelf() {
				title.FontSize(10)
			}
			if chosen {
				title.FontWeight(600)
			}
			// At nine cards across the strip is too narrow for a count; the
			// version list is still one click away in the card's menu.
			if n := len(a.versionsOf(g)); n > 1 && a.simuiShelf() && a.tileW >= 108 {
				ui.Text(c, fmt.Sprintf("版%d", n)).FontSize(9).
					TextColor(ui.Hex(fg).Alpha(0.75))
			}
		})
	})
}

// cardActions is what a card does when it is pointed at: take the
// click, play on a double click or Enter, take dropped dumps, merge when one is
// dragged onto another with Ctrl held, and open their own menu on the right
// button.
func (a *App) cardActions(c *ui.Context, t *ui.Theme, b ui.Element, g library.Game, idx int) {
	// A click chooses the card; a second one on the same card, soon enough,
	// starts it. Enter on the chosen card does the same — the key reaches the
	// element that has the focus, and the card takes it when it is pressed.
	if b.DoubleClicked() || b.Shortcut(0, ui.KeyEnter) {
		a.chosen, a.lastGame = idx, g.ID
		a.launchChosen()
	} else if b.Clicked() {
		now := time.Now()
		if a.lastClick == g.ID && now.Sub(a.lastClickAt) < 650*time.Millisecond {
			a.lastClick, a.lastClickAt = 0, now
			a.chosen, a.lastGame = idx, g.ID
			a.launchChosen()
		} else {
			a.lastClick, a.lastClickAt = g.ID, now
			a.chosen, a.lastGame = idx, g.ID
		}
	}

	// A dump dragged from Explorer onto this card is filed under it: the drop
	// writes a note in the library, and the rom stays in its folder.
	if files := b.DroppedFiles(); len(files) > 0 {
		a.mergeDumps(g, files)
	}

	// 按住 Ctrl 拖一张卡到另一张上，两张合成一张：被拖的那局成为这一卡的
	// 改版，名字不同也照并。只有按着 Ctrl 这张卡才是拖的来源，所以平时拖动
	// 卡片不会顺手抓走一局。
	if c.Modifiers()&ui.Ctrl != 0 {
		b.Drag(cardDrag{id: g.ID})
	}
	if d, ok := ui.DragOver[cardDrag](b); ok && d.id != g.ID {
		b.Border(2, t.Accent)
	}
	if d, ok := ui.Drop[cardDrag](b); ok && d.id != g.ID {
		a.mergeCards(d.id, g.ID)
	}

	// The card's own menu, on the right button: its fields can be corrected
	// from here without opening the database. Each card owns its open flag, so
	// the popup stays where it was opened.
	if b.Hovered() {
		a.hoverGame = g.ID
	}
	open := a.menuOpen(g.ID)
	m := ui.ContextMenuBase(c, b, open)
	if *open {
		a.menuFor(g.ID)
		m.Popup(func(panel ui.Element) { a.cardMenuPanel(c, t, panel, g) })
	} else if a.menuGame == g.ID {
		a.shutMenu()
	}
}

// cardField is one row of the card's menu: which column it writes, what it is
// called on this shelf, what the game has there now, and how it is corrected —
// editable, or 游戏名 which is typed in rather than picked from a list (there
// is no list of every name in the shelf worth showing).
type cardField struct {
	key, label, value string
	editable          bool
	typeIn            bool
}

// fields are the rows a card's menu offers, in the order the menu lists them:
// the hardware first, then who made it, what it is, which core runs it, and
// its name.
func (a *App) fields(g library.Game) []cardField {
	hardware := "机种"
	p := a.lib.Platform(g.PlatformKey)
	if p != nil && p.Group == "arcade" {
		hardware = "基板"
	}
	maker := a.lib.MakerOf(g)
	// 厂商 能改的只有街机与 DOS 货架：那里的厂商是游戏自己的发行商，写错了
	// 就该能改。家用机的厂商是机器本身的制造商（NINTENDO、SONY），改它等于
	// 说这台 FC 不是任天堂做的，没有意义。
	editableMaker := p != nil && (p.Group == "arcade" || p.Group == library.DOSGroup)
	genre := g.Genre
	if genre == "" {
		genre = "未标注类型"
	}
	core := a.lib.CoreOf(g)
	if core == "" {
		core = "未指定"
	}
	return []cardField{
		{"machine", hardware, a.lib.MachineNameOf(g), true, false},
		{"publisher", "厂商", maker, editableMaker, false},
		{"genre", "游戏类型", genre, true, false},
		{"core", "核心", core, true, false},
		// 名字能改：双击（或单击）直接在输入框里改。它不是一列，所以没有
		// 可选的值列表。
		{"title", "游戏名", g.Title, true, true},
	}
}

// cardMenuPanel fills the panel of a card's menu: the game and its fields,
// or — after a click on one — the values it could take, or — after a double
// click — a field to type the value in.
func (a *App) cardMenuPanel(c *ui.Context, t *ui.Theme, panel ui.Element, g library.Game) {
	panel.Width(288).Padding(8).Radius(16).
		Background(ui.Hex("#1b1d26f7")).
		Border(1, ui.Hex("#ffffff2e")).
		Shadow(0, 26, 56, 0, ui.Hex("#000000e6"))
	panel.Children(func() {
		ui.Column(c).Gap(2).Children(func() {
			ui.Row(c).Height(30).PaddingX(8).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, g.Title).FontSize(12).FontWeight(600).TextColor(t.Text).
					SingleLine().Grow(1)
				ui.Text(c, romNameOf(g)).FontSize(10).TextColor(t.TextMuted.Alpha(0.55)).
					SingleLine()
			})
			ui.Box(c).Height(1).Background(ui.Hex("#ffffff1f"))

			switch {
			case a.cardEdit:
				a.fieldInput(c, t, g)
			case a.cardField != "":
				a.fieldValues(c, t, g)
			default:
				a.fieldList(c, t, g)
			}
		})
	})
}

// fieldList is the menu at rest: one row per field, its value on the right.
// 游戏名那一行能改名，但点了不筛：一筛整个货架只剩一张卡，那不是看名字的
// 意思。所以它单击直接进输入框，不弹值列表。
func (a *App) fieldList(c *ui.Context, t *ui.Theme, g library.Game) {
	for _, f := range a.fields(g) {
		f := f
		row := ui.ButtonBase(c).Height(32).PaddingX(9).Radius(9).Gap(10).
			AlignItems(ui.Center)
		if row.Hovered() {
			row.Background(ui.Hex("#ffffff10"))
		}
		row.Children(func() {
			ui.Text(c, f.label).FontSize(11).TextColor(t.TextMuted.Alpha(0.8)).Width(58)
			ui.Text(c, f.value).FontSize(12).FontWeight(500).
				TextColor(t.Text.Alpha(0.9)).SingleLine().Grow(1)
		})
		// 游戏名没有可选的值列表，所以单击就直接进输入框；别的字段单击先看
		// 能改成什么，双击才自己打字。
		switch {
		case f.typeIn && (row.Clicked() || row.DoubleClicked()):
			a.cardField, a.cardEdit, a.cardText = f.key, true, f.value
		case row.DoubleClicked():
			a.cardField, a.cardEdit, a.cardText = f.key, true, f.value
		case row.Clicked():
			a.cardField, a.cardEdit = f.key, false
		}
	}
	ui.Box(c).Height(1).Background(ui.Hex("#ffffff1f"))
	a.favoriteRow(c, t, g)
	// A dump that shares its title with others can be sent out on its own: it
	// keeps a card of its own from then on (取消合并).
	if len(a.verMembers[a.verFam[g.ID]]) > 1 {
		a.splitRow(c, t, g)
	}
	a.folderRow(c, t, g)
	// 最下面一段是这台机器上的 ips 补丁：只有 数据/ips 里真有这个 rom 的补丁才画，
	// 不弹第二个窗口，行尾的开关当场开关。
	a.ipsSection(c, t, g)
}

// romNameOf is the dump's file name without its extension, which the card's
// menu shows at its top right: several dumps can hang under one title, and the
// name tells which one this is.
func romNameOf(g library.Game) string { return romStem(g.RomPath) }

// cardPicture is the picture a card shows now: 封面 is the box cover of the
// dump that plays for it — the card's own when that dump has none — and 标题 is
// the title screen. A shelf without box art falls through to the one picture it
// has, so every other shelf is untouched.
func (a *App) cardPicture(g library.Game) string {
	if a.shelfMode() == viewShot {
		return a.cardCover(g)
	}
	if b := a.versionTarget(g).BoxArt; b != "" {
		return b
	}
	if g.BoxArt != "" {
		return g.BoxArt
	}
	return a.cardCover(g)
}

// cardCover is the title screen a card shows for its dump: the cover of the
// dump that plays for it, and the card's own when that dump has none — so
// switching the default version switches the picture too.
func (a *App) cardCover(g library.Game) string {
	if c := a.versionTarget(g).Cover; c != "" {
		return c
	}
	return g.Cover
}

// splitRow is the menu's 取消合并: this dump stops being a version of the title
// it is filed under and gets a card of its own. The dumps beside it stay as they
// were — only this one comes apart.
func (a *App) splitRow(c *ui.Context, t *ui.Theme, g library.Game) {
	row := ui.ButtonBase(c).Height(32).PaddingX(9).Radius(9).
		AlignItems(ui.Center).Gap(8)
	if row.Hovered() {
		row.Background(ui.Hex("#ffffff10"))
	}
	row.Children(func() {
		ui.Text(c, "⇱").FontSize(12).TextColor(t.TextMuted.Alpha(0.85))
		ui.Text(c, "取消合并").FontSize(12).FontWeight(500).
			TextColor(t.Text.Alpha(0.9)).SingleLine().Grow(1)
		ui.Text(c, "只取消这一个").FontSize(10).TextColor(t.TextMuted.Alpha(0.6))
	})
	if row.Clicked() {
		a.splitDump(g.ID)
	}
}

// favoriteRow is the menu's own button: it stars the card, which puts it on
// the bar's 收藏 page, or takes the star away.
func (a *App) favoriteRow(c *ui.Context, t *ui.Theme, g library.Game) {
	row := ui.ButtonBase(c).Height(32).PaddingX(9).Radius(9).
		AlignItems(ui.Center).Gap(8)
	if row.Hovered() {
		row.Background(ui.Hex("#ffffff10"))
	}
	row.Children(func() {
		star, label := "☆", "添加收藏"
		if g.Favorite {
			star, label = "★", "取消收藏"
		}
		ui.Text(c, star).FontSize(13).TextColor(t.Accent)
		ui.Text(c, label).FontSize(12).FontWeight(500).
			TextColor(t.Text.Alpha(0.9)).SingleLine().Grow(1)
	})
	if row.Clicked() {
		a.toggleFavorite(g.ID)
	}
}

// folderRow is the menu's last line: the two folders this dump lives in, side
// by side. 拖动、替换 rom 都在资源管理器里做，所以只把目录打开，不改任何东西。
func (a *App) folderRow(c *ui.Context, t *ui.Theme, g library.Game) {
	ui.Row(c).Height(30).Gap(6).Children(func() {
		a.folderButton(c, t, "rom 目录", filepath.Dir(filepath.Join(a.root, "rom", filepath.FromSlash(g.RomPath))))
		a.folderButton(c, t, "封面目录", filepath.Join(a.root, "数据", "covers"))
	})
}

func (a *App) folderButton(c *ui.Context, t *ui.Theme, label, dir string) {
	b := ui.ButtonBase(c).Height(30).Radius(9).Grow(1).PaddingX(9).
		AlignItems(ui.Center).Justify(ui.Center).
		Border(1, ui.Hex("#ffffff24"))
	if b.Hovered() {
		b.Background(ui.Hex("#ffffff10")).Border(1, ui.Hex("#ffffff4d"))
	}
	b.Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(t.Text.Alpha(0.85)).SingleLine().
			Grow(1).TextAlign(ui.Center)
	})
	b.Label("打开 " + label)
	if b.Clicked() {
		a.openFolder(dir)
	}
}

// openFolder shows a folder in Explorer; a folder that is not there says so in
// the status line instead of opening some other place.
func (a *App) openFolder(dir string) {
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		a.status = "目录不存在：" + dir
		return
	}
	cmd := exec.Command("explorer.exe", dir)
	if err := cmd.Start(); err != nil {
		a.status = "打不开目录：" + err.Error()
	}
}

// fieldValues is the menu after a click: what that field could be set to.
func (a *App) fieldValues(c *ui.Context, t *ui.Theme, g library.Game) {
	var label string
	for _, f := range a.fields(g) {
		if f.key == a.cardField {
			label = f.label
		}
	}
	ui.Row(c).Height(28).PaddingX(6).Gap(6).AlignItems(ui.Center).Children(func() {
		back := ui.ButtonBase(c).Height(22).PaddingX(8).Radius(7)
		if back.Hovered() {
			back.Background(ui.Hex("#ffffff12"))
		}
		back.Children(func() {
			ui.Text(c, "返回").FontSize(10.5).TextColor(t.TextMuted)
		})
		if back.Clicked() {
			a.cardField, a.cardEdit = "", false
		}
		ui.Text(c, label).FontSize(11).FontWeight(600).TextColor(t.Text.Alpha(0.9))
		ui.Text(c, fmt.Sprint(len(a.values(a.cardField, g)))).FontSize(10).
			TextColor(t.TextMuted.Alpha(0.6))
	})

	vals := a.values(a.cardField, g)
	ui.Scroll(c).Height(min(float32(30*len(vals)+8), 216)).Children(func() {
		ui.Column(c).Gap(2).Children(func() {
			for _, v := range vals {
				v := v
				row := ui.ButtonBase(c).Height(28).PaddingX(9).Radius(8).
					AlignItems(ui.Center).Gap(8)
				if v == currentValue(a.fields(g), a.cardField) {
					row.Background(ui.Hex("#e8763a24"))
				} else if row.Hovered() {
					row.Background(ui.Hex("#ffffff10"))
				}
				row.Children(func() {
					ui.Text(c, v).FontSize(12).TextColor(t.Text).SingleLine().Grow(1)
					if v == currentValue(a.fields(g), a.cardField) {
						ui.Text(c, "✓").FontSize(10).TextColor(t.Accent)
					}
				})
				if row.DoubleClicked() {
					a.cardEdit, a.cardText = true, v
				} else if row.Clicked() {
					a.assign(a.cardField, v)
				}
			}
		})
	})
}

// fieldInput is the menu after a double click: the value typed in.
func (a *App) fieldInput(c *ui.Context, t *ui.Theme, g library.Game) {
	var label string
	for _, f := range a.fields(g) {
		if f.key == a.cardField {
			label = f.label
		}
	}
	ui.Row(c).Height(28).PaddingX(9).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(11).FontWeight(600).TextColor(t.Text.Alpha(0.9))
	})
	box := ui.Box(c).Height(32).PaddingX(10).Radius(9).
		Background(ui.Hex("#0d0f16a6")).Border(1, ui.Hex("#ffffff33")).
		AlignItems(ui.Center)
	box.Children(func() {
		in := ui.TextInputBase(c.Key("cardedit"), &a.cardText).Fill().FontSize(12).
			TextColor(t.Text).Placeholder("输入" + label).Label(label)
		if in.Submitted() {
			a.assign(a.cardField, a.cardText)
		}
	})
	ui.Row(c).Height(30).PaddingX(9).Gap(8).AlignItems(ui.Center).Children(func() {
		save := a.chipBase(c, 24, true)
		save.Children(func() {
			ui.Text(c, "保存").FontSize(11).FontWeight(600).TextColor(t.Text)
		})
		if save.Clicked() {
			a.assign(a.cardField, a.cardText)
		}
		cancel := a.chipBase(c, 24, false)
		cancel.Children(func() {
			ui.Text(c, "取消").FontSize(11).TextColor(t.TextMuted)
		})
		if cancel.Clicked() {
			a.cardField, a.cardEdit = "", false
		}
		ui.Text(c, "回车也行").FontSize(10).TextColor(t.TextMuted.Alpha(0.55))
	})
}

// currentValue is the value a field holds now, the one the list ticks.
func currentValue(fs []cardField, key string) string {
	for _, f := range fs {
		if f.key == key {
			return f.value
		}
	}
	return ""
}

// statusBar is the line under the grid: what happened, the offer to fill in
// missing covers, and what the bar's chips add up to.
func (a *App) statusBar(c *ui.Context, t *ui.Theme) {
	ui.Row(c).Absolute().Left(26).Right(26).Bottom(12).Gap(12).
		AlignItems(ui.Center).Children(func() {
		ui.Text(c, a.status).FontSize(11).TextColor(t.TextMuted).SingleLine().Grow(1)
		if a.fetching {
			ui.Text(c, fmt.Sprintf("补全中 %d/%d", a.fetched, a.fetchAll)).
				FontSize(11).FontWeight(500).TextColor(t.Accent)
		} else if a.missing > 0 {
			btn := a.chipBase(c, 26, false)
			if btn.Hovered() {
				btn.Border(1, ui.Hex("#ffffff4d"))
			}
			btn.Children(func() {
				ui.Text(c, fmt.Sprintf("补全封面 %d", a.missing)).FontSize(11).
					FontWeight(500).TextColor(t.Text)
			})
			if btn.Clicked() {
				a.fetchCovers()
			}
		}
		ui.Text(c, fmt.Sprintf("%s · %d 个游戏 · 双击或 Enter 启动",
			a.scopeName(), len(a.shown))).FontSize(11).
			TextColor(t.TextMuted).Opacity(0.6).SingleLine()
	})
}

func (a *App) message(c *ui.Context, t *ui.Theme, title, detail string) {
	ui.Column(c).Fill().Center().Gap(8).Children(func() {
		ui.Text(c, title).FontSize(16).FontWeight(600).TextColor(t.Text)
		if detail != "" {
			ui.Text(c, detail).FontSize(12).TextColor(t.TextMuted).SingleLine()
		}
	})
}

// initial is the letter or character a cover-less game shows instead of
// its cover.
func initial(title string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		return "?"
	}
	r, _ := utf8.DecodeRuneInString(title)
	return strings.ToUpper(string(r))
}
