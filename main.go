package main

import (
	"context"
	"embed"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/RGonzalezTech/rp-companion/internal/bridge"
	"github.com/RGonzalezTech/rp-companion/internal/core/characters"
	"github.com/RGonzalezTech/rp-companion/internal/core/config"
	"github.com/RGonzalezTech/rp-companion/internal/core/db"
	"github.com/RGonzalezTech/rp-companion/internal/core/history"
	"github.com/RGonzalezTech/rp-companion/internal/core/llm"
	"github.com/RGonzalezTech/rp-companion/internal/core/overlay"
	"github.com/RGonzalezTech/rp-companion/internal/core/quickphrases"
	"github.com/RGonzalezTech/rp-companion/internal/platform"
)

// VERSIONINFO and manifest are embedded by wails3 generate syso during build.
// Do NOT run `go generate` locally — it creates resource.syso which conflicts
// with the wails3-generated wails_windows_amd64.syso at link time.

//go:embed assets/appicon.png
var trayIcon []byte

//go:embed all:frontend/dist
var assets embed.FS

// Version is replaced by CI at release time from the git tag.
// Keep "dev" as the default for local development builds.
var Version = "dev"

var (
	logLevel = flag.String("log-level", "info", "Log level (debug, info, warn, error)")
	logFile  = flag.String("log-file", "auto", "Log file path ('auto' = LogDir/app.log, '' = stderr, or a path)")
)

// Compile-time check: the platform pinner satisfies the bridge's interface.
var _ bridge.WindowPinner = (*platform.WindowPinner)(nil)

// Compile-time check: the overlay controller satisfies the bridge's interface.
var _ bridge.OverlayController = (*overlay.Controller)(nil)

// wireOverlay builds the overlay surface and controller and routes the tray
// Show item and window focus loss through it. It returns nil (and leaves the
// default tray behavior) when the surface is unavailable.
//
// Every controller call made from a Wails callback is dispatched with `go`:
// the controller holds its mutex across Wails window calls that block on the
// UI thread, so calling it synchronously from the UI thread could deadlock.
func wireOverlay(app *application.App, trayMgr platform.TrayManager, pinner *platform.WindowPinner,
	configSvc *config.Service, appService *bridge.AppService, overlayMode bool) *overlay.Controller {
	surface, err := platform.NewOverlaySurface(trayMgr.Window(), app, pinner)
	if err != nil {
		slog.Warn("platform: overlay mode unavailable", "err", err)
		return nil
	}
	ctrl := overlay.NewController(surface, overlay.NewConfigBoundsStore(configSvc))
	appService.SetOverlayController(ctrl)

	trayMgr.SetOnShow(func() {
		if ctrl.Enabled() {
			go ctrl.Summon()
			return
		}
		// Keep in step with the default Show path in internal/platform/tray_windows.go (handleShow).
		win, ok := trayMgr.Window().(*application.WebviewWindow)
		if !ok || win == nil {
			return
		}
		win.Show()
		win.Focus()
		app.Event.Emit(platform.FocusInputEvent)
	})

	// WindowLostFocus also fires for focus moves inside our own process
	// (child windows, WebView Tab-out), so only drop to passive when the
	// foreground really left the app. It is hooked on every app window: after
	// clicking Settings and then WoW, only Settings loses focus. The handler
	// dispatches with `go`; LostFocus while passive/off is a no-op, so a
	// child closing is harmless.
	onLostFocus := platform.ForeignFocusLoss(surface.ForegroundWindow, ctrl.LostFocus)
	lostFocusHandler := func(*application.WindowEvent) { onLostFocus() }
	// The main window already exists (tray setup creates it); OnCreate covers
	// the Settings/Character windows opened later. Registered before app.Run.
	app.Window.OnCreate(func(w application.Window) {
		w.OnWindowEvent(events.Common.WindowLostFocus, lostFocusHandler)
	})

	if win, ok := trayMgr.Window().(*application.WebviewWindow); ok && win != nil {
		win.OnWindowEvent(events.Common.WindowLostFocus, lostFocusHandler)

		if overlayMode {
			// ApplicationStarted fires before the window has an HWND; wait for
			// the runtime-ready event, once. SetEnabled is idempotent anyway.
			var once sync.Once
			var unregister func()
			unregister = win.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
				once.Do(func() {
					go func() {
						if unregister != nil {
							unregister()
						}
						if err := ctrl.SetEnabled(true); err != nil {
							slog.Warn("failed to enable overlay mode", "err", err)
						}
					}()
				})
			})
		}
	}
	return ctrl
}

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

	// ---- API key check ----
	cfg := configSvc.GetConfig()
	apiKey := strings.TrimSpace(cfg.LLMAPIKey)
	if envKey := strings.TrimSpace(os.Getenv("OPENROUTER_API_KEY")); envKey != "" {
		apiKey = envKey
	}

	// ---- Create Wails app early (needed for error dialogs) ----
	app := application.New(application.Options{
		Name:        "RP Companion",
		Description: "WoW roleplay companion app",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	if apiKey == "" {
		if isServerMode {
			slog.Warn("no OpenRouter API key configured — LLM features will fail at runtime")
		} else {
			d := app.Dialog.Error()
			d.SetTitle("API Key Required")
			d.SetMessage("No OpenRouter API key configured.\n\nSet the OPENROUTER_API_KEY environment variable or configure an API key in Settings.")
			d.AddButton("OK")
			d.Show()
			slog.Error("no OpenRouter API key configured — exiting")
			os.Exit(1)
		}
	}

	// ---- Wire core services ----
	// Open (or create) the SQLite database.
	database, err := db.Open(platform.DatabasePath(appName))
	if err != nil {
		slog.Error("failed to open database", "err", err)
		d2 := app.Dialog.Error()
		d2.SetTitle("Fatal Error")
		d2.SetMessage("Failed to open database:\n" + err.Error())
		d2.AddButton("OK")
		d2.Show()
		os.Exit(1)
	}
	defer database.Close()

	// LLM client.
	llmClient := llm.NewClient(llm.ClientConfig{
		BaseURL:     cfg.LLMBaseURL,
		APIKey:      apiKey,
		Model:       cfg.LLMModel,
		Temperature: cfg.LLMTemperature,
		MaxTokens:   cfg.LLMMaxTokens,
	})

	// Core services.
	charSvc := characters.NewService(database, llmClient)
	qpSvc := quickphrases.NewQuickPhraseService(database)
	histSvc := history.NewHistoryService(database)

	// Clipboard manager — handles copy-to-clipboard after translation.
	clipboardMgr := platform.NewClipboardManager()

	// Bridge app service — fully wired.
	appService := bridge.NewAppService(configSvc, llmClient, charSvc, qpSvc, histSvc, clipboardMgr)
	appService.SetLLMClientFactory(func(cfg llm.ClientConfig) bridge.LLMClient {
		return llm.NewClient(cfg)
	})
	appService.SetApp(app)
	appService.SetVersion(Version)
	app.RegisterService(application.NewService(appService))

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

			// ---- Always-on-top (main window + open child windows) ----
			// Child windows (Settings, Character editor) follow the pin when open.
			childWindows := func() []any {
				var out []any
				for _, name := range []string{bridge.SettingsWindowName, bridge.CharacterEditorWindowName} {
					if w, ok := app.Window.GetByName(name); ok {
						out = append(out, w)
					}
				}
				return out
			}
			pinner, err := platform.NewWindowPinner(trayMgr.Window(), childWindows)
			if err != nil {
				slog.Warn("platform: always-on-top unavailable", "err", err)
				pinner = nil
			} else {
				if cfg.AlwaysOnTop {
					if err := pinner.SetAlwaysOnTop(true); err != nil {
						slog.Warn("failed to apply always-on-top", "err", err)
					}
				}
				appService.SetWindowPinner(pinner)
			}

			// ---- Overlay mode ----
			ctrl := wireOverlay(app, trayMgr, pinner, configSvc, appService, cfg.OverlayMode)

			// ---- Hotkey binder ----
			// summon runs on the hotkey message-pump thread: Show -> BringToFront -> Focus.
			summon := func() {
				if ctrl != nil && ctrl.Enabled() {
					ctrl.Summon()
					return
				}
				win, ok := trayMgr.Window().(*application.WebviewWindow)
				if !ok || win == nil {
					return
				}
				win.Show()
				if err := platform.BringToFront(win); err != nil {
					slog.Warn("bring to front failed", "err", err)
				}
				win.Focus()
				app.Event.Emit(platform.FocusInputEvent)
			}
			binder := platform.NewHotkeyBinder(platform.NewHotkeyManager(), summon)
			hk := cfg.Hotkey
			if strings.TrimSpace(hk) == "" {
				hk = "Ctrl+Shift+T"
			}
			if err := binder.Bind(hk); err != nil {
				slog.Warn("failed to register hotkey", "hotkey", hk, "err", err)
			}
			appService.SetHotkeyBinder(binder)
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
