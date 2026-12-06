//go:build windows && !server

package platform

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	user32              = syscall.NewLazyDLL("user32.dll")
	findWindow          = user32.NewProc("FindWindowW")
	isIconicProc        = user32.NewProc("IsIconic")
	showWindow          = user32.NewProc("ShowWindow")
	setForegroundWindow = user32.NewProc("SetForegroundWindow")
)

const (
	SW_RESTORE = 9
	runKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`
)

// WindowsLifecycleManager implements LifecycleManager for Windows desktop builds.
type WindowsLifecycleManager struct{}

// restoreExistingWindow attempts to find and focus the existing app window.
// It searches by window class "WailsWebView" and title matching the app name.
func restoreExistingWindow(appName string) {
	className, _ := syscall.UTF16PtrFromString("WailsWebView")
	title, _ := syscall.UTF16PtrFromString(appName)

	hwnd, _, _ := findWindow.Call(uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(title)))
	if hwnd == 0 {
		// Fallback: try just by title
		hwnd, _, _ = findWindow.Call(0, uintptr(unsafe.Pointer(title)))
	}
	if hwnd == 0 {
		return // couldn't find the window, exit silently
	}

	// Restore if minimized
	isIconic, _, _ := isIconicProc.Call(hwnd)
	if isIconic != 0 {
		showWindow.Call(hwnd, SW_RESTORE)
	}

	// Bring to foreground
	setForegroundWindow.Call(hwnd)
}

// EnsureSingleInstance creates a named mutex. If the mutex already exists
// (ERROR_ALREADY_OWNER / ERROR_ALREADY_EXISTS), another instance is running
// and shouldExit is returned as true.
func (l *WindowsLifecycleManager) EnsureSingleInstance(appName string) (bool, error) {
	mutexName := "Global\\" + strings.ReplaceAll(appName, "-", "_") + "_SingleInstance"
	mutexNameUTF16, err := windows.UTF16PtrFromString(mutexName)
	if err != nil {
		return false, fmt.Errorf("platform: invalid mutex name %q: %w", mutexName, err)
	}

	handle, err := windows.CreateMutex(nil, false, mutexNameUTF16)
	if err != nil {
		// The Go syscall wrapper may return ERROR_ALREADY_EXISTS as an error.
		// When it does, another instance is already running.
		if err == windows.ERROR_ALREADY_EXISTS {
			restoreExistingWindow(appName)
			return true, nil
		}
		return false, fmt.Errorf("platform: CreateMutex %q: %w", mutexName, err)
	}

	// Keep the handle alive for the process lifetime — closing it would
	// release the mutex and allow another instance to start.
	_ = handle

	// On some Windows/Go versions, the error goes through GetLastError
	// instead of the return value.
	if windows.GetLastError() == windows.ERROR_ALREADY_EXISTS {
		restoreExistingWindow(appName)
		return true, nil
	}
	return false, nil
}

// RecoverPanic writes a crash log from a recovered panic value.
// Callers should defer this in main() to capture unhandled panics.
func (l *WindowsLifecycleManager) RecoverPanic(logDir string) {
	if r := recover(); r != nil {
		timestamp := time.Now().UTC().Format("20060102T150405Z")
		crashFile := filepath.Join(logDir, "crash-"+timestamp+".log")

		if err := os.MkdirAll(logDir, 0755); err != nil {
			slog.Error("platform: cannot create crash dir", "dir", logDir, "err", err)
			panic(r)
		}

		stack := debug.Stack()
		content := fmt.Sprintf("panic: %v\n\n%s", r, string(stack))

		if err := os.WriteFile(crashFile, []byte(content), 0644); err != nil {
			slog.Error("platform: crash log write failed", "path", crashFile, "err", err)
		} else {
			slog.Info("platform: crash log written", "path", crashFile)
		}

		// Re-panic so the runtime can exit normally.
		panic(r)
	}
}

// SetAutoStart writes or removes the app from HKCU\...\Run.
func (l *WindowsLifecycleManager) SetAutoStart(appName string, enabled bool) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return fmt.Errorf("platform: open Run key: %w", err)
	}
	defer key.Close()

	if enabled {
		exe, err := os.Executable()
		if err != nil {
			return fmt.Errorf("platform: get executable path: %w", err)
		}
		if err := key.SetStringValue(appName, exe); err != nil {
			return fmt.Errorf("platform: set auto-start: %w", err)
		}
		slog.Info("platform: auto-start enabled", "app", appName, "path", exe)
	} else {
		if err := key.DeleteValue(appName); err != nil {
			// Deleting a non-existent value is not an error on Windows.
			// The registry package returns an error if the value doesn't exist.
			if err != registry.ErrNotExist {
				return fmt.Errorf("platform: remove auto-start: %w", err)
			}
		}
		slog.Info("platform: auto-start disabled", "app", appName)
	}
	return nil
}

// IsWebView2Available checks the registry for the Edge WebView2 runtime.
// Key: HKLM\SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}
func (l *WindowsLifecycleManager) IsWebView2Available() bool {
	key, err := registry.OpenKey(
		registry.LOCAL_MACHINE,
		`SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`,
		registry.QUERY_VALUE,
	)
	if err != nil {
		return false
	}
	defer key.Close()
	return true
}
