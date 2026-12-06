//go:build server || !windows

package platform

// StubClipboardManager implements ClipboardManager as a no-op
// for server-mode and non-Windows builds.
type StubClipboardManager struct{}

// SetText is a no-op on server / non-Windows.
func (s *StubClipboardManager) SetText(text string) error { return nil }

// GetClipboardText returns an empty string on server / non-Windows.
func (s *StubClipboardManager) GetClipboardText() (string, error) { return "", nil }
