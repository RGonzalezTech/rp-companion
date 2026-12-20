//go:build windows && !server

package platform

import "testing"

func TestWindowsTray_SetOnShowOverridesShow(t *testing.T) {
	var m TrayManager = &WindowsTrayManager{}
	called := 0
	m.SetOnShow(func() { called++ })
	m.(*WindowsTrayManager).handleShow()
	if called != 1 {
		t.Fatalf("onShow called %d times, want 1", called)
	}
}
