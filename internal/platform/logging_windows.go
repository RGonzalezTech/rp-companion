//go:build windows && !server

package platform

import (
	"log/slog"
	"os"
	"path/filepath"
)

// SetupLogging configures the global structured logger.
//
//   - logLevel: "debug", "info", "warn", or "error" (default "info").
//   - logFileFlag: "" → writes JSON to os.Stderr.
//     "auto" → writes to LogDir(appName)/app.log.
//     any other path → writes to that exact path.
//
// Returns a cleanup function that closes the log file (safe to call even
// when writing to stderr — it is a no-op in that case).
func (l *WindowsLifecycleManager) SetupLogging(appName, logLevel, logFileFlag string) (cleanup func()) {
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

	opts := &slog.HandlerOptions{Level: level}

	// No file flag — write JSON to stderr.
	if logFileFlag == "" {
		handler := slog.NewJSONHandler(os.Stderr, opts)
		slog.SetDefault(slog.New(handler))
		return func() {} // no-op cleanup
	}

	// Resolve the log path.
	var logPath string
	if logFileFlag == "auto" {
		logPath = filepath.Join(LogDir(appName), "app.log")
	} else {
		logPath = logFileFlag
	}

	// Ensure the directory exists.
	dir := filepath.Dir(logPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		// Fall back to stderr if we can't create the log directory.
		handler := slog.NewJSONHandler(os.Stderr, opts)
		slog.SetDefault(slog.New(handler))
		slog.Error("platform.SetupLogging: cannot create log directory, falling back to stderr", "dir", dir, "err", err)
		return func() {}
	}

	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		handler := slog.NewJSONHandler(os.Stderr, opts)
		slog.SetDefault(slog.New(handler))
		slog.Error("platform.SetupLogging: cannot open log file, falling back to stderr", "path", logPath, "err", err)
		return func() {}
	}

	handler := slog.NewJSONHandler(f, opts)
	slog.SetDefault(slog.New(handler))

	return func() {
		f.Close()
	}
}
