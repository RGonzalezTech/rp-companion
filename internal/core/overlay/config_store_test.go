package overlay

import (
	"testing"

	"github.com/RGonzalezTech/rp-companion/internal/core/config"
)

type fakeConfigStore struct{ cfg config.AppConfig }

func (f *fakeConfigStore) GetConfig() config.AppConfig { return f.cfg }

func (f *fakeConfigStore) UpdateConfig(fn func(*config.AppConfig)) error {
	fn(&f.cfg)
	return nil
}

func TestConfigBoundsStore_RoundTrip(t *testing.T) {
	cs := &fakeConfigStore{}
	bs := NewConfigBoundsStore(cs)

	if r, ok := bs.OverlayBounds(); ok || r != (Rect{}) {
		t.Fatalf("initial OverlayBounds() = %v, %v; want zero, false", r, ok)
	}

	want := Rect{-1200, 40, 540, 480}
	if err := bs.SaveOverlayBounds(want); err != nil {
		t.Fatalf("SaveOverlayBounds: %v", err)
	}

	c := cs.cfg
	if c.OverlayX != -1200 || c.OverlayY != 40 || c.OverlayW != 540 || c.OverlayH != 480 || !c.OverlayHasBounds {
		t.Errorf("config after save = X%d Y%d W%d H%d has=%v", c.OverlayX, c.OverlayY, c.OverlayW, c.OverlayH, c.OverlayHasBounds)
	}

	if r, ok := bs.OverlayBounds(); !ok || r != want {
		t.Errorf("OverlayBounds() = %v, %v; want %v, true", r, ok, want)
	}
}
