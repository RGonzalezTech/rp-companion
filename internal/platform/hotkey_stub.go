//go:build server || !windows

package platform

import "errors"

// StubHotkeyManager implements HotkeyManager for server-mode
// and non-Windows builds.
type StubHotkeyManager struct{}

// Register returns "hotkeys not supported on this platform".
func (s *StubHotkeyManager) Register(modifiers string, key string, callback func()) error {
	return errors.New("hotkeys not supported on this platform")
}

// Unregister returns "hotkeys not supported on this platform".
func (s *StubHotkeyManager) Unregister() error {
	return errors.New("hotkeys not supported on this platform")
}
