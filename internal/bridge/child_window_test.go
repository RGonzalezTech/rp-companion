package bridge

import (
	"testing"

	"github.com/RGonzalezTech/rp-companion/internal/core/config"
	"github.com/RGonzalezTech/rp-companion/internal/core/overlay"
)

func TestChildWindowOptions_CarriesAlwaysOnTop(t *testing.T) {
	for _, pinned := range []bool{true, false} {
		o := childWindowOptions(SettingsWindowName, "T", "/?x", 540, 700, 420, 500, pinned)
		if o.AlwaysOnTop != pinned {
			t.Errorf("AlwaysOnTop = %v, want %v", o.AlwaysOnTop, pinned)
		}
		if o.Name != SettingsWindowName || o.Title != "T" || o.URL != "/?x" ||
			o.Width != 540 || o.Height != 700 || o.MinWidth != 420 || o.MinHeight != 500 || o.Frameless {
			t.Errorf("unexpected options: %+v", o)
		}
	}
}

type pinCfgStore struct{ cfg config.AppConfig }

func (m *pinCfgStore) GetConfig() config.AppConfig { return m.cfg }
func (m *pinCfgStore) UpdateConfig(fn func(cfg *config.AppConfig)) error {
	fn(&m.cfg)
	return nil
}

type stateOnlyOverlay struct{ state overlay.State }

func (f *stateOnlyOverlay) SetEnabled(bool) error { return nil }
func (f *stateOnlyOverlay) Dismiss()              {}
func (f *stateOnlyOverlay) State() overlay.State  { return f.state }

// Child windows must open top-most while the overlay is on, even with the
// user's pin off, or they appear behind the top-most overlay (I1).
func TestPinnedNow_FollowsPinOrOverlay(t *testing.T) {
	cases := []struct {
		name string
		pin  bool
		ctrl OverlayController
		want bool
	}{
		{"no pin, no controller", false, nil, false},
		{"pin, no controller", true, nil, true},
		{"no pin, overlay off", false, &stateOnlyOverlay{overlay.StateOff}, false},
		{"no pin, overlay passive", false, &stateOnlyOverlay{overlay.StatePassive}, true},
		{"no pin, overlay interactive", false, &stateOnlyOverlay{overlay.StateInteractive}, true},
		{"pin, overlay off", true, &stateOnlyOverlay{overlay.StateOff}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := NewAppServiceWithConfig(&pinCfgStore{cfg: config.AppConfig{AlwaysOnTop: c.pin}})
			if c.ctrl != nil {
				s.SetOverlayController(c.ctrl)
			}
			if got := s.pinnedNow(); got != c.want {
				t.Errorf("pinnedNow() = %v, want %v", got, c.want)
			}
		})
	}
}
