//go:build server || !windows

package platform

// DataDir resolves the base directory for all app data.
// On server and non-Windows builds, returns a fixed relative path.
func DataDir(appName string) string {
	return "./data"
}

// ConfigDir returns the configuration directory (same as DataDir).
func ConfigDir(appName string) string { return DataDir(appName) }

// LogDir returns the log directory under the data directory.
func LogDir(appName string) string { return DataDir(appName) + "/logs" }

// CrashDir returns the crash dump directory under the data directory.
func CrashDir(appName string) string { return DataDir(appName) + "/crashes" }

// DatabasePath returns the full path to the SQLite database file.
func DatabasePath(appName string) string { return DataDir(appName) + "/data.db" }
