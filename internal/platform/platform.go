// Package platform defines OS-level interfaces that abstract windowing, tray,
// lifecycle, and system detection behind build-tag-guarded implementations.
//
// All interfaces in this file use standard Go types — zero Wails imports —
// so internal/core/ can depend on platform without pulling in the GUI toolkit.
package platform

// TrayManager owns the system-tray lifecycle for desktop (non-server) builds.
type TrayManager interface {
	// Setup creates the tray icon, menus, and window bindings.
	// The app parameter is *application.App on Windows; stubs receive nil.
	Setup(app any) error

	// SetIcon replaces the tray icon at runtime.
	SetIcon(icon []byte)

	// Window returns the main webview window, or nil if not yet created.
	Window() any

	// SetOnShow replaces what the tray's Show item does. A nil fn restores
	// the default (show, focus, emit FocusInputEvent).
	SetOnShow(fn func())
}

// ClipboardManager abstracts OS clipboard operations.
type ClipboardManager interface {
	// SetText copies the given text to the system clipboard.
	SetText(text string) error

	// GetClipboardText reads text from the system clipboard.
	// Primarily used for round-trip testing; callers should not
	// rely on this for production clipboard monitoring.
	GetClipboardText() (string, error)
}

// HotkeyManager abstracts global hotkey registration.
type HotkeyManager interface {
	// Register registers a global hotkey with the given modifiers and key.
	// modifiers is a "+"-joined string of "Ctrl", "Alt", "Shift", "Win".
	// key is a single key name such as "A" or "F1".
	// callback is invoked on the hotkey message pump goroutine.
	Register(modifiers string, key string, callback func()) error

	// Unregister releases the registered hotkey.
	Unregister() error
}

// LifecycleManager handles single-instance enforcement, crash recovery,
// and platform capability detection.
type LifecycleManager interface {
	// EnsureSingleInstance returns shouldExit=true if another instance
	// of the named application is already running (Windows: named mutex).
	EnsureSingleInstance(appName string) (shouldExit bool, err error)

	// RecoverPanic writes a crash log from a recovered panic value.
	// Callers should defer this in main() to capture unhandled panics.
	RecoverPanic(logDir string)

	// SetAutoStart enables (+) or disables (-) automatic startup with the
	// user session via registry (HKCU\Software\Microsoft\Windows\CurrentVersion\Run).
	SetAutoStart(appName string, enabled bool) error

	// IsWebView2Available reports whether the Microsoft Edge WebView2
	// runtime is installed (Windows: registry check; stubs return true).
	IsWebView2Available() bool

	// SetupLogging configures structured JSON logging with the given level
	// and optional file output. Returns a cleanup function the caller must
	// defer.
	SetupLogging(appName string, level string, logFile string) func()
}
