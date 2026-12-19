//go:build server || !windows

package platform

// StubTrayManager implements TrayManager as a no-op for server-mode
// and non-Windows builds.
type StubTrayManager struct{}

// Setup is a no-op on server / non-Windows.
func (s *StubTrayManager) Setup(app any) error { return nil }

// SetIcon is a no-op on server / non-Windows.
func (s *StubTrayManager) SetIcon(icon []byte) {}

// Window returns nil on stub builds.
func (s *StubTrayManager) Window() any { return nil }

// SetOnShow is a no-op on server / non-Windows.
func (s *StubTrayManager) SetOnShow(fn func()) {}
