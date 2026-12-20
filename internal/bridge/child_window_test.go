package bridge

import "testing"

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
