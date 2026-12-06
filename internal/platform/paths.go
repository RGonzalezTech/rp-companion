//go:build windows && !server

package platform

import (
	"os"
	"path/filepath"
	"strings"
)

// testExeOverride allows tests to substitute os.Executable() with a
// controlled path. Set only from _test.go files; zero means use real.
var testExeOverride string

func exePath() string {
	if testExeOverride != "" {
		return filepath.Clean(testExeOverride)
	}
	exe, err := os.Executable()
	if err != nil {
		exe = os.Args[0]
	}
	return exe
}

// DataDir resolves the base directory for all app data (config, logs, DBs).
// If a .portable file exists next to the executable, or if the executable
// lives in a non-standard location (not Program Files), use the exe directory.
// Otherwise, use %APPDATA%/<appName>.
func DataDir(appName string) string {
	exe := exePath()
	exeDir := filepath.Dir(exe)

	// Sentinel file: .portable in exe directory → portable mode
	if _, err := os.Stat(filepath.Join(exeDir, ".portable")); err == nil {
		return exeDir
	}

	// Fallback: if exe is not in a system path, assume portable
	if !isSystemPath(exeDir) {
		return exeDir
	}

	// Installed mode
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return exeDir
	}
	return filepath.Join(appData, appName)
}

// ConfigDir returns the configuration directory (same as DataDir).
func ConfigDir(appName string) string { return DataDir(appName) }

// LogDir returns the log directory under the data directory.
func LogDir(appName string) string { return filepath.Join(DataDir(appName), "logs") }

// CrashDir returns the crash dump directory under the data directory.
func CrashDir(appName string) string { return filepath.Join(DataDir(appName), "crashes") }

// DatabasePath returns the full path to the SQLite database file.
func DatabasePath(appName string) string { return filepath.Join(DataDir(appName), "data.db") }

// isSystemPath returns true if the path looks like a standard install location.
func isSystemPath(dir string) bool {
	lower := strings.ToLower(dir)
	return strings.Contains(lower, "program files") ||
		strings.Contains(lower, "programdata") ||
		strings.Contains(lower, `windows\system32`)
}
