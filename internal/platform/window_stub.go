//go:build server || !windows

package platform

// WindowPinner is a no-op on server / non-Windows builds.
type WindowPinner struct{}

// NewWindowPinner accepts anything on server / non-Windows builds.
func NewWindowPinner(win any, children func() []any) (*WindowPinner, error) {
	return &WindowPinner{}, nil
}

// SetAlwaysOnTop is a no-op on server / non-Windows builds.
func (p *WindowPinner) SetAlwaysOnTop(enabled bool) error { return nil }

// SetOverlayHold is a no-op on server / non-Windows builds.
func (p *WindowPinner) SetOverlayHold(on bool) error { return nil }

// BringToFront is a no-op on server / non-Windows builds.
func BringToFront(win any) error { return nil }
