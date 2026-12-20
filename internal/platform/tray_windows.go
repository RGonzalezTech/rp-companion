//go:build windows && !server

package platform

import (
	"fmt"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// WindowsTrayManager creates a system-tray icon with Show/Quit menu items
// and a main webview window. It implements TrayManager for Windows desktop builds.
type WindowsTrayManager struct {
	app  *application.App
	tray *application.SystemTray
	win  *application.WebviewWindow

	mu     sync.Mutex
	onShow func()
}

// Setup creates the main window, system tray, and context menu.
// The app parameter must be a *application.App.
func (m *WindowsTrayManager) Setup(app any) error {
	wailsApp, ok := app.(*application.App)
	if !ok {
		return fmt.Errorf("platform: expected *application.App, got %T", app)
	}
	m.app = wailsApp

	m.win = m.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "RP Companion",
		Width:     540,
		Height:    480,
		MinWidth:  440,
		MinHeight: 400,
		URL:       "/",
	})

	m.tray = m.app.SystemTray.New()
	m.tray.SetLabel(m.app.Config().Name)

	menu := m.app.NewMenu()
	menu.Add("Show").OnClick(func(ctx *application.Context) {
		m.handleShow()
	})
	menu.Add("Quit").OnClick(func(ctx *application.Context) {
		m.app.Quit()
	})
	m.tray.SetMenu(menu)

	return nil
}

// SetOnShow replaces what the Show menu item does. A nil fn restores the
// default: show, focus and emit FocusInputEvent.
func (m *WindowsTrayManager) SetOnShow(fn func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onShow = fn
}

// handleShow runs the Show hook if one is set, else the default path. The
// hook is called outside the lock.
func (m *WindowsTrayManager) handleShow() {
	m.mu.Lock()
	fn := m.onShow
	m.mu.Unlock()
	if fn != nil {
		fn()
		return
	}
	m.win.Show()
	m.win.Focus()
	m.app.Event.Emit(FocusInputEvent)
}

// SetIcon replaces the tray icon from raw bytes (PNG/ICO).
func (m *WindowsTrayManager) SetIcon(icon []byte) {
	if m.tray != nil {
		m.tray.SetIcon(icon)
	}
}

// Window returns the main webview window managed by this tray.
func (m *WindowsTrayManager) Window() any {
	return m.win
}
