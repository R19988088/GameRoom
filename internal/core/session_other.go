//go:build !windows

package core

import (
	"errors"
	"image"
)

// ErrUnsupported is what a build off Windows answers: the cores this launcher
// runs are Windows libraries.
var ErrUnsupported = errors.New("core: only windows runs these cores")

// Session is a game step by step; elsewhere there is none.
type Session struct{}

// Start refuses: no core here.
func Start(corePath, romPath, systemDir string) (*Session, error) { return nil, ErrUnsupported }

// Run does nothing.
func (s *Session) Run() {}

// SetKeys does nothing.
func (s *Session) SetKeys(keys keyMasks) {}

// SetKeyBinds does nothing.
func (s *Session) SetKeyBinds(port int, m map[int]int) {}

// SetPads does nothing.
func (s *Session) SetPads(pads padMasks) {}

// SetPad does nothing.
func (s *Session) SetPad(pads map[int]bool) {}

// Frame is never a picture.
func (s *Session) Frame() any { return nil }

// Snapshot is never a picture either.
func (s *Session) Snapshot() *image.RGBA { return nil }

// OnFrame does nothing.
func (s *Session) OnFrame(f func()) {}

// Pause does nothing.
func (s *Session) Pause(on bool) {}

// Paused is never paused.
func (s *Session) Paused() bool { return false }

// Step does nothing.
func (s *Session) Step() {}

// Do runs nothing here.
func (s *Session) Do(f func() error) error { return nil }

// CanState reports no save state.
func (s *Session) CanState() bool { return false }

// StateSize is 0.
func (s *Session) StateSize() int { return 0 }

// SaveState has no state to give.
func (s *Session) SaveState() ([]byte, error) { return nil, ErrUnsupported }

// LoadState has no state to take.
func (s *Session) LoadState(data []byte) error { return ErrUnsupported }

// Close does nothing.
func (s *Session) Close() {}

// CorePath is never a core.
func CorePath(dir, name string) string { return "" }
