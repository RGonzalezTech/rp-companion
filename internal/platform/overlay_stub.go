//go:build server || !windows

package platform

import "github.com/RGonzalezTech/rp-companion/internal/core/overlay"

// OverlaySurface is a no-op overlay.Surface on server / non-Windows builds.
type OverlaySurface struct{}

var _ overlay.Surface = (*OverlaySurface)(nil)

// NewOverlaySurface accepts anything on server / non-Windows builds.
func NewOverlaySurface(win any, app any, pinner *WindowPinner) (*OverlaySurface, error) {
	return &OverlaySurface{}, nil
}

// ForegroundWindow always returns 0 on stub builds.
func (s *OverlaySurface) ForegroundWindow() uintptr { return 0 }

// RestoreForeground is a no-op on stub builds.
func (s *OverlaySurface) RestoreForeground(h uintptr) error { return nil }

// Enter is a no-op on stub builds.
func (s *OverlaySurface) Enter() error { return nil }

// Exit is a no-op on stub builds.
func (s *OverlaySurface) Exit() error { return nil }

// ApplyPassive is a no-op on stub builds.
func (s *OverlaySurface) ApplyPassive() error { return nil }

// ApplyInteractive is a no-op on stub builds.
func (s *OverlaySurface) ApplyInteractive() error { return nil }

// ShowNoActivate is a no-op on stub builds.
func (s *OverlaySurface) ShowNoActivate() {}

// Bounds returns a zero rect on stub builds.
func (s *OverlaySurface) Bounds() overlay.Rect { return overlay.Rect{} }

// SetBounds is a no-op on stub builds.
func (s *OverlaySurface) SetBounds(overlay.Rect) {}

// WorkAreas returns nil on stub builds.
func (s *OverlaySurface) WorkAreas() []overlay.Rect { return nil }

// NotifyState is a no-op on stub builds.
func (s *OverlaySurface) NotifyState(overlay.State) {}
