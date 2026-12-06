//go:build server || !windows

package platform

import (
	"log/slog"
	"os"
)

// SetupLogging configures the global structured logger. On server-mode and
// non-Windows builds, logFileFlag is ignored (always writes JSON to stderr).
func (l *StubLifecycleManager) SetupLogging(appName, logLevel, logFileFlag string) (cleanup func()) {
	var level slog.Level
	switch logLevel {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: level})
	slog.SetDefault(slog.New(handler))
	return func() {}
}
