//go:build server || !windows

package platform

// StubLifecycleManager implements LifecycleManager as a pass-through for
// server-mode and non-Windows builds.
type StubLifecycleManager struct{}

// EnsureSingleInstance always returns false (no conflict) on non-Windows.
func (l *StubLifecycleManager) EnsureSingleInstance(appName string) (bool, error) {
	return false, nil
}

// RecoverPanic is a no-op on non-Windows.
func (l *StubLifecycleManager) RecoverPanic(logDir string) {}

// IsWebView2Available always returns true on non-Windows (WebView2 is a
// Windows-only concern; stubs assume the equivalent runtime exists).
func (l *StubLifecycleManager) IsWebView2Available() bool { return true }

// SetAutoStart is a no-op on non-Windows.
func (l *StubLifecycleManager) SetAutoStart(appName string, enabled bool) error {
	return nil
}
