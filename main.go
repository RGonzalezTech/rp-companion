package main

import (
	"context"
	"embed"
	"flag"
	"log/slog"
	"os"
	"os/signal"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/RGonzalezTech/rp-companion/internal/bridge"
	"github.com/RGonzalezTech/rp-companion/internal/core/config"
	"github.com/RGonzalezTech/rp-companion/internal/platform"
)

// VERSIONINFO and manifest are embedded by wails3 generate syso during build.
// Do NOT run `go generate` locally — it creates resource.syso which conflicts
// with the wails3-generated wails_windows_amd64.syso at link time.

//go:embed assets/appicon.png
var trayIcon []byte

//go:embed all:frontend/dist
var assets embed.FS

// Version is injected at build time via ldflags.
var Version = "dev"

var (
	logLevel = flag.String("log-level", "info", "Log level (debug, info, warn, error)")
	logFile  = flag.String("log-file", "auto", "Log file path ('auto' = LogDir/app.log, '' = stderr, or a path)")
)

func main() {
	flag.Parse()

	appName := "rp-companion"

	// ---- Platform lifecycle ----
	lifecycle := platform.NewLifecycleManager()

	// ---- Structured logging ----
	cleanupLog := lifecycle.SetupLogging(appName, *logLevel, *logFile)
	defer cleanupLog()

	shouldExit, err := lifecycle.EnsureSingleInstance(appName)
	if err != nil {
		slog.Error("platform: single-instance check failed", "err", err)
	}
	if shouldExit {
		slog.Warn("platform: another instance is already running, exiting")
		return
	}

	// Crash recovery: defer a panic handler that writes crash logs.
	defer lifecycle.RecoverPanic(platform.CrashDir(appName))

	// ---- Core application ----
	// Graceful shutdown: cancel the root context on SIGINT/SIGTERM.
	// Pass ctx to any long-running operations that should stop on shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Load config (portable-aware path).
	configPath := platform.ConfigDir(appName) + "/config.toml"
	configSvc, err := config.NewService(configPath)
	if err != nil {
		slog.Error("config service init failed, using defaults", "err", err)
		configSvc, _ = config.NewService("") // fallback to in-memory defaults
	}

	// Apply configured log level (config overrides flag default).
	if configSvc.LogLevel() != "" && *logLevel == "info" {
		*logLevel = configSvc.LogLevel()
		cleanupLog()
		cleanupLog = lifecycle.SetupLogging(appName, *logLevel, *logFile)
	}

	appService := bridge.NewAppServiceWithConfig(configSvc)

	app := application.New(application.Options{
		Name:        "rp-companion",
		Description: "Modern web-tech desktop companion app",
		Services: []application.Service{
			application.NewService(appService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	// ---- Platform tray & window ----
	// Only create desktop windows/tray when not running in headless Server Mode.
	if !application.System.IsServer() {
		if !lifecycle.IsWebView2Available() {
			slog.Error("platform: WebView2 runtime not found — running in headless tray-only mode")
			slog.Error("platform: install WebView2 from https://developer.microsoft.com/microsoft-edge/webview2/")
		} else {
			trayMgr := platform.NewTrayManager()
			if err := trayMgr.Setup(app); err != nil {
				slog.Error("platform: tray setup failed", "err", err)
			}
			trayMgr.SetIcon(trayIcon)
		}
	}

	// Trigger graceful shutdown on SIGINT/SIGTERM.
	go func() {
		<-ctx.Done()
		slog.Info("shutting down...")
		app.Quit()
	}()

	if err := app.Run(); err != nil {
		slog.Error("application run failed", "err", err)
		os.Exit(1)
	}
}
