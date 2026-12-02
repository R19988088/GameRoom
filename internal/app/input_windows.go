package app

import (
	"math"
	"strings"
	"syscall"
	"unsafe"

	"github.com/R19988088/GameRoom/internal/core"
)

var (
	procGetCursorPos   = syscall.NewLazyDLL("user32.dll").NewProc("GetCursorPos")
	procGetClientRect  = syscall.NewLazyDLL("user32.dll").NewProc("GetClientRect")
	procClientToScreen = syscall.NewLazyDLL("user32.dll").NewProc("ClientToScreen")
	procKeyState       = syscall.NewLazyDLL("user32.dll").NewProc("GetAsyncKeyState")
)

type winPoint struct{ X, Y int32 }
type winRect struct{ Left, Top, Right, Bottom int32 }

// pumpMouse hands the pointer to the game once per core frame. For a DOS or
// PC-98 game the core's mouse is relative — it has no absolute position to be
// told — so the frontend keeps the guest cursor's place itself and every frame
// moves it the rest of the way to where the pointer is on the picture. The
// result is that the guest cursor and the desktop pointer sit in the same place
// instead of drifting apart at the core's own speed. The core's own
// mickeys-per-pixel depends on the video mode (measured: 640/video width
// horizontally, 2 vertically), so the step is scaled by the picture's size, not
// by the window's.
func (a *App) pumpMouse(s *core.Session) {
	if s == nil {
		return
	}
	if !a.mouseFollow.Load() {
		a.pumpMouseRelative(s)
		return
	}
	fw, fh := s.Size()
	if fw <= 0 || fh <= 0 {
		return
	}
	var cursor winPoint
	if r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor))); r == 0 {
		return
	}
	var box winRect
	hwnd := a.hwnd.Load()
	if hwnd == 0 {
		return
	}
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&box)))
	origin := winPoint{}
	procClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&origin)))
	w := float64(box.Right - box.Left)
	h := float64(box.Bottom - box.Top)
	if w <= 0 || h <= 0 {
		return
	}
	cx := float64(cursor.X - origin.X)
	cy := float64(cursor.Y - origin.Y)

	// A new video mode is a new cursor: DOSBox resets its mouse to the middle of
	// the screen, and the place kept here starts there too.
	if fw != a.mouseFW || fh != a.mouseFH {
		a.mouseGX = (float64(fw) - 1) / 2
		a.mouseGY = (float64(fh) - 1) / 2
		a.mouseFW, a.mouseFH = fw, fh
	}

	ratio := float64(math.Float32frombits(a.mouseRatio.Load()))
	if ratio <= 0 {
		ratio = float64(s.Aspect())
	}
	if ratio <= 0 {
		ratio = float64(fw) / float64(fh)
	}
	var left, top, pw, ph float64
	if ratio > w/h {
		pw, ph = w, w/ratio
		top = (h - ph) / 2
	} else {
		pw, ph = h*ratio, h
		left = (w - pw) / 2
	}
	nx := (cx - left) / pw
	ny := (cy - top) / ph

	state := core.MouseState{}
	if nx >= 0 && nx <= 1 && ny >= 0 && ny <= 1 {
		tx := nx * float64(fw-1)
		ty := ny * float64(fh-1)
		dx := tx - a.mouseGX
		dy := ty - a.mouseGY
		// A step this size stays under DOSBox's double-speed threshold and keeps
		// a jump across the picture from crossing it in one frame.
		const maxStep = 24.0
		dx = math.Max(-maxStep, math.Min(maxStep, dx))
		dy = math.Max(-maxStep, math.Min(maxStep, dy))
		// Measured on 1.0-preview8: horizontal mickeys per guest pixel is
		// 640/width (2 at 320, 1 at 640); vertical is 2 at both 200 and 480.
		mpx := 640.0 / float64(fw)
		mpxy := 2.0
		sx := int16(math.Round(dx * mpx))
		sy := int16(math.Round(dy * mpxy))
		state.DX, state.DY = sx, sy
		a.mouseGX += float64(sx) / mpx
		a.mouseGY += float64(sy) / mpxy
		state.X = uint16(math.Max(0, math.Min(0x7fff, a.mouseGX/float64(fw-1)*0x7fff)))
		state.Y = uint16(math.Max(0, math.Min(0x7fff, a.mouseGY/float64(fh-1)*0x7fff)))
		// np2kai reads RETRO_DEVICE_MOUSE's X/Y as movement since the last frame,
		// not as a place on the picture. Handing it the 0..0x7fff pointer would
		// fling the guest cursor across the screen every frame, and a click would
		// land nowhere near the button under the pointer.
		if strings.Contains(strings.ToLower(a.padCore), "np2kai") {
			state.X = uint16(sx)
			state.Y = uint16(sy)
		}
		if pressed(0x01) {
			state.Buttons |= 1
		}
		if pressed(0x02) {
			state.Buttons |= 2
		}
		if pressed(0x04) {
			state.Buttons |= 4
		}
		a.mouseSeen = true
	} else {
		a.mouseSeen = false
	}
	s.SetMouse(state)
	a.mouseX, a.mouseY = cx, cy
}

// pumpMouseRelative is the old path for a machine with a pad: its core reads a
// mouse as movement since the last frame, so the movement of the host pointer is
// handed over as it is.
func (a *App) pumpMouseRelative(s *core.Session) {
	fw, fh := s.Size()
	if fw <= 0 || fh <= 0 {
		return
	}
	var cursor winPoint
	if r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor))); r == 0 {
		return
	}
	var box winRect
	hwnd := a.hwnd.Load()
	if hwnd == 0 {
		return
	}
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&box)))
	origin := winPoint{}
	procClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&origin)))
	w := float64(box.Right - box.Left)
	h := float64(box.Bottom - box.Top)
	if w <= 0 || h <= 0 {
		return
	}
	cx := float64(cursor.X - origin.X)
	cy := float64(cursor.Y - origin.Y)

	ratio := float64(math.Float32frombits(a.mouseRatio.Load()))
	if ratio <= 0 {
		ratio = float64(s.Aspect())
	}
	if ratio <= 0 {
		ratio = float64(fw) / float64(fh)
	}
	var left, top, pw, ph float64
	if ratio > w/h {
		pw, ph = w, w/ratio
		top = (h - ph) / 2
	} else {
		pw, ph = h*ratio, h
		left = (w - pw) / 2
	}
	nx := (cx - left) / pw
	ny := (cy - top) / ph

	state := core.MouseState{}
	if nx >= 0 && nx <= 1 && ny >= 0 && ny <= 1 {
		state.X = uint16(nx * 0x7fff)
		state.Y = uint16(ny * 0x7fff)
		if pressed(0x01) {
			state.Buttons |= 1
		}
		if pressed(0x02) {
			state.Buttons |= 2
		}
		if pressed(0x04) {
			state.Buttons |= 4
		}
		if a.mouseSeen {
			state.DX = int16((cx - a.mouseX) * float64(fw) / pw)
			state.DY = int16((cy - a.mouseY) * float64(fh) / ph)
		}
	}
	a.mouseX, a.mouseY, a.mouseSeen = cx, cy, true
	s.SetMouse(state)
}

// pressed is a mouse button as the system reports it.
func pressed(vk int) bool {
	st, _, _ := procKeyState.Call(uintptr(vk))
	return st&0x8000 != 0
}
