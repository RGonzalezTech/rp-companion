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
