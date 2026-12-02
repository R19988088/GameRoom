//go:build windows

package app

import "syscall"

var procGetDpiForWindow = syscall.NewLazyDLL("user32.dll").NewProc("GetDpiForWindow")

// uiScale is how many pixels one DIP is drawn at in this window: 1 at 96 DPI,
// 1.75 at 175%. MyGo's frame buffer reports its size in pixels while the UI is
// laid out in DIPs, so the grid has to be cut from this window's DIP width.
func uiScale(hwnd uintptr) float32 {
	if hwnd == 0 {
		return 1
	}
	dpi, _, _ := procGetDpiForWindow.Call(hwnd)
	if dpi == 0 {
		return 1
	}
	return float32(dpi) / 96
}
