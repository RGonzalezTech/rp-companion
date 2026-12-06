# Wails v3.0+ Rules & Anti-Hallucination Cheat Sheet

**Target:** Wails v3.0.0+ (stable Oct 2026) with Go 1.26+.
**CRITICAL:** Do **NOT** use Wails v2 APIs. Wails v3 is an explicit object-oriented API.

## Forbidden Wails v2 Patterns (NEVER EMIT)
- ❌ `github.com/wailsapp/wails/v2/...`
- ❌ `runtime.EventsEmit(ctx, ...)` or `runtime.WindowShow(ctx)`
- ❌ Passing `context.Context` into `OnStartup(ctx)` just to hold runtime references
- ❌ `wails dev` / `wails build` (v3 CLI binary is **`wails3`**)

## Required Wails v3 Patterns (ALWAYS USE)

### 1. Imports & Application Setup
```go
import (
    "embed"
    "github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

app := application.New(application.Options{
    Name:        "MyCompanionApp",
    Description: "Lightweight Windows companion app",
    Services: []application.Service{
        application.NewService(myService),
    },
    Assets: application.AssetOptions{
        Handler: application.AssetFileServerFS(assets),
    },
})
```

### 2. Platform & Server-Mode Detection
Use `application.System` so shared code compiles cleanly on Windows, macOS, Linux, and `-tags server` without fragile `#ifdef` sprawl:
```go
if !application.System.IsServer() {
    // Safe to create windows and system tray
    win := app.Window.NewWithOptions(application.WebviewWindowOptions{
        Title:  "MyCompanionApp",
        Width:  960,
        Height: 640,
        URL:    "/",
    })
    _ = win
}
```

### 3. System Tray (Companion App Presence)
```go
systray := app.SystemTray.New()
systray.SetIcon(iconBytes)
systray.SetLabel("MyCompanionApp")

menu := app.NewMenu()
menu.Add("Show").OnClick(func(ctx *application.Context) {
    win.Show()
    win.Focus()
})
menu.Add("Quit").OnClick(func(ctx *application.Context) {
    app.Quit()
})
systray.SetMenu(menu)
```

### 4. TypeScript Binding Generation
Always generate **interfaces** (`-i`) and clean stale files (`-clean`):
```bash
wails3 generate bindings -ts -i -clean
```
- Output directory defaults to `frontend/bindings/`.
- Frontend runtime package is `@wailsio/runtime`.
- Vite dev server port must respect `process.env.WAILS_VITE_PORT || 9245` with `strictPort: true`.

### 5. Server Build Mode (Headless CI & E2E)
Build a CGO-free HTTP server binary that serves the exact same Go services and `frontend/dist` with zero GUI dependencies:
```bash
go build -tags server -o bin/app-server .
# or
wails3 build -tags server
```

### 6. CLI & Optional MCP Server
- `wails3 init -n <name> -t react` (`react`, `svelte`, `vue`, `vanilla` are TypeScript by default; `-js` suffix is plain JS).
- `wails3 dev` — hot-reload dev mode + automatic binding regeneration.
- `wails3 build GOOS=windows` / `wails3 package GOOS=windows` — Windows `.exe` and NSIS installer.
- `wails3 mcp --root . --stdio` — built-in project MCP server for safe agentic project management.

### 7. Android Target (Opt-In)
The `build/android/` directory is **not** included in this template to keep the
repository lean for desktop-only projects. To regenerate full Android support:

```bash
# Scaffold a fresh Wails v3 skeleton into a temp directory
wails3 init -n temp-android -t react -d /tmp/wails-android-scaffold

# Copy the android build harness into your project
cp -r /tmp/wails-android-scaffold/build/android build/android

# Re-add the Taskfile include (add this line under "includes:" in Taskfile.yml):
#   android: ./build/android/Taskfile.yml

# Clean up
rm -rf /tmp/wails-android-scaffold
```

Then build for Android with `wails3 task android:build`.
