package overlay

import "github.com/RGonzalezTech/rp-companion/internal/core/config"

// ConfigStore is the slice of config.Service the bounds store needs.
type ConfigStore interface {
	GetConfig() config.AppConfig
	UpdateConfig(func(*config.AppConfig)) error
}

// NewConfigBoundsStore returns a BoundsStore that keeps the overlay bounds
// in the app config (overlay_x/y/w/h, overlay_has_bounds).
func NewConfigBoundsStore(cs ConfigStore) BoundsStore { return configBoundsStore{cs} }

type configBoundsStore struct{ cs ConfigStore }

func (s configBoundsStore) SaveOverlayBounds(r Rect) error {
	return s.cs.UpdateConfig(func(c *config.AppConfig) {
		c.OverlayX, c.OverlayY, c.OverlayW, c.OverlayH = r.X, r.Y, r.W, r.H
		c.OverlayHasBounds = true
	})
}

func (s configBoundsStore) OverlayBounds() (Rect, bool) {
	c := s.cs.GetConfig()
	if !c.OverlayHasBounds {
		return Rect{}, false
	}
	return Rect{c.OverlayX, c.OverlayY, c.OverlayW, c.OverlayH}, true
}
