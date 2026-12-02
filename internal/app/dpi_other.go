//go:build !windows

package app

// uiScale is 1 away from Windows, where the UI is already laid out in points.
func uiScale(hwnd uintptr) float32 { return 1 }
