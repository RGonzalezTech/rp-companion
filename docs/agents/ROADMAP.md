# GUI_Template Roadmap — Bottom-Up, Dependency-Ordered

Generated from 3-subagent consolidated audit (2026-12-04). Every phase builds
on the one before it. Nothing in Phase N depends on Phase N+1; everything in
Phase N+1 assumes Phase N is done.

```mermaid
graph TD
    subgraph Phase0["Phase 0: Bug Fixes (what's broken now)"]
        P0A["Fix bridge error contract"]
        P0B["Fix fresh-clone verify gate"]
        P0C["Embed VERSIONINFO resource"]
    end

    subgraph Phase1["Phase 1: Platform Layer (the missing foundation)"]
        P1A["Create internal/platform/ package"]
        P1B["Single-instance mutex"]
        P1C["Crash dump / panic recovery"]
        P1D["Structured logging (slog)"]
        P1E["System tray icon"]
        P1F["WebView2-absent runtime detection"]
        P1G["Application manifest (DPI + supportedOS)"]
        P1H["Portable mode path resolution"]
        P1I["WebView2 host sharing strategy"]
    end

    subgraph Phase2["Phase 2: Production Infrastructure"]
        P2A["Config file support (portable-aware)"]
        P2B["Auto-start / login-item registration"]
        P2C["Auto-update skeleton"]
        P2D["Error type sentinels (core → UI)"]
    end

    subgraph Phase3["Phase 3: Second Vertical Slice"]
        P3A["ConfigService (read/write local config)"]
        P3B["Real bridge transformation (core→DTO divergence)"]
        P3C["Settings UI page"]
    end

    subgraph Phase4["Phase 4: Verification Strengthening"]
        P4A["go test -race in CI + verify"]
        P4B["E2E tests for both vertical slices"]
        P4C["gofmt + prettier + staticcheck gates"]
        P4D["Benchmarks + bundle-size enforcement"]
    end

    subgraph Phase5["Phase 5: Developer Experience"]
        P5A["Human-readable GETTING_STARTED.md"]
        P5B["bootstrap.sh cross-platform fixes"]
        P5C["Honest README (lightweight → modern web-tech)"]
        P5D["AGENTS.md human-reader preamble"]
    end

    subgraph Phase6["Phase 6: Edge Cases & Final Polish"]
        P6A["Remaining TEST-PLAN gaps"]
        P6B["CI runs tests on Windows"]
        P6C["Code signing docs"]
        P6D["Installer smoke test in CI"]
    end

    Phase0 --> Phase1
    Phase1 --> Phase2
    Phase2 --> Phase3
    Phase3 --> Phase4
    Phase4 --> Phase5
    Phase5 --> Phase6

    P0C --> P1G
    P1A --> P1B
    P1A --> P1C
    P1A --> P1F
    P1A --> P1H
    P1A --> P1I
    P1D --> P1C
    P1H --> P2A
    P1H --> P1D
    P2A --> P2B
    P2A --> P2C
    P2A --> P3A
    P3A --> P3B
    P3B --> P3C
```

## Current Status (2026-12-05)

| Phase | Status |
|-------|--------|
| Phase 0 (Bug Fixes) | ✅ Complete |
| Phase 1 (Platform Layer) | ✅ Complete |
| Phase 2 (Production Infrastructure) | ✅ Complete |
| Phase 3 (Second Vertical Slice) | ✅ Complete |
| Phase 4 (Verification Strengthening) | 🚧 Partial — race detector in CI, E2E smoke-only, no bundle-size gate |
| Phase 5 (Developer Experience) | ✅ Mostly done — README, GETTING_STARTED, AGENTS.md exist |
| Phase 6 (Edge Cases & Polish) | 📋 Not started |

**Overall:** ~80% of the roadmap is implemented. Phases 0-3 and 5 are substantially complete.
Phase 4 (verification hardening) and Phase 6 (edge cases) are the remaining work for v1.0.

---

**Target audience:** This template is for complex desktop apps with beautiful
React UIs and solid Go backends. Not for 30-line tray utilities. The roadmap
assumes multi-service apps with real UI, local databases, and HTTP API delegation.
If you want a bare-minimum tray poller, this is the wrong tool — use `walk` or
raw Win32. If you want a production-grade desktop app framework where the UI
matters as much as the backend, keep reading.

---

## Phase 0: Fix What's Broken Now

These are bugs, not missing features. They block development and ship-readiness.
Every later phase assumes these are fixed.

### P0.1 — Fix bridge error contract (CRITICAL)

**Problem:** `app_service.go:27` returns `(HealthDTO{Healthy:false, Message: err.Error()}, err)`.
This violates the project's own Go rules (partial DTO + non-nil error).
Wails v3 runtime behavior on this dual return is undefined.

**Fix:**
```go
// Before:
return HealthDTO{Healthy: false, Message: err.Error()}, err

// After — zero-valued DTO on error:
return HealthDTO{}, err
```

The TypeScript side already extracts error text from the rejected Promise via
`catch (e: unknown) { setError(e instanceof Error ? e.message : String(e)); }`.
No frontend changes needed. The bridge test `TestCheckHealth_MapsErrorPath` at
line 57 checks `dto.Healthy` is false — update it to check `dto.Message == ""`
(zero-valued DTO) or assert the DTO is the zero value.

**Files:** `internal/bridge/app_service.go`, `internal/bridge/app_service_test.go`

**Depends on:** nothing

---

### P0.2 — Fix fresh-clone verify gate (HIGH)

**Problem:** `frontend/dist` in `.gitignore`. `//go:embed all:frontend/dist` in `main.go`.
`go vet ./...` parses main.go and fails on clean clone because the embed target
doesn't exist. `wails3 task verify` is broken from zero.

**Fix (pick one):**
- **(A) Recommended:** Change `test:go` to `go vet ./internal/...` so it skips
  main.go. Embed validation happens at build time, not vet time.
- **(B)** Commit a `frontend/dist/.gitkeep` and adjust `.gitignore` to ignore
  only built assets within `dist/`, not the directory itself.
- **(C)** Document that `cd frontend && npm run build` must precede verify.
  (Worst option — adds tribal knowledge.)

**Files:** `Taskfile.yml`, `.gitignore`, possibly `frontend/dist/.gitkeep`

**Depends on:** nothing

---

### P0.3 — Embed VERSIONINFO resource in Windows binary

**Problem:** The compiled .exe has no VERSIONINFO resource. Task Manager shows
a blank "Description" column. "Add/Remove Programs" shows no publisher or version.
Windows Defender treats unsigned binaries without version metadata more
suspiciously. Right-click → Properties → Details is completely empty.

**Implementation:** Use `goversioninfo` (or `rsrc`) to embed a VERSIONINFO
resource. Create a `versioninfo.json` at the repo root:

```json
{
  "FixedFileInfo": {
    "FileVersion": {
      "Major": 0, "Minor": 1, "Patch": 0, "Build": 0
    },
    "ProductVersion": {
      "Major": 0, "Minor": 1, "Patch": 0, "Build": 0
    },
    "FileFlagsMask": "3f",
    "FileFlags": "00",
    "FileOS": "040004",
    "FileType": "01",
    "FileSubType": "00"
  },
  "StringFileInfo": {
    "Comments": "",
    "CompanyName": "",
    "FileDescription": "gui-template",
    "FileVersion": "0.1.0",
    "InternalName": "",
    "LegalCopyright": "",
    "LegalTrademarks": "",
    "OriginalFilename": "gui-template.exe",
    "PrivateBuild": "",
    "ProductName": "gui-template",
    "ProductVersion": "0.1.0",
    "SpecialBuild": ""
  },
  "VarFileInfo": {
    "Translation": {
      "LangID": "0409",
      "CharsetID": "04B0"
    }
  },
  "IconPath": "",
  "ManifestPath": ""
}
```

Wire into the build pipeline: `go generate` runs `goversioninfo` before
`go build`. Add `//go:generate goversioninfo -64` to `main.go`. The
bootstrap.sh should populate CompanyName and ProductName from the
bootstrap parameters.

**Files:** `versioninfo.json` (new), `main.go` (add `//go:generate` directive),
`bootstrap.sh` (populate version fields)

**Depends on:** nothing

---

## Phase 1: Platform Layer — The Missing Foundation

The architecture diagram shows three Go layers. One of them doesn't exist.
This phase builds it. Everything in Phase 2+ depends on the abstractions
created here.

### P1.1 — Create internal/platform/ package

**Problem:** ARCHITECTURE.md and AGENTS.md both describe `internal/platform/`
with TrayManager, HotkeyManager, and SecretStore interfaces. The directory is
empty. The tray code is inlined in main.go with no injection point for testing.

**What to build:**

```
internal/platform/
  platform.go          — interfaces (TrayManager, LifecycleManager)
  tray_windows.go      — //go:build windows && !server
  tray_stub.go         — //go:build server || !windows
  lifecycle_windows.go — single-instance mutex, crash recovery
  lifecycle_stub.go    — server-mode no-ops
```

**Interfaces to define:**
```go
// platform.go
package platform

type TrayManager interface {
    Setup(app any) error  // takes *application.App, wires tray + menu
    SetIcon(icon []byte)
}

type LifecycleManager interface {
    EnsureSingleInstance(appName string) (shouldExit bool, err error)
    SetupCrashRecovery(logDir string)
    IsWebView2Available() bool
}
```

Wire through `main.go` so the platform layer is injectable and testable.
Extract the existing tray code from `main.go:53-63` into `tray_windows.go`.

**Files (new):** `internal/platform/platform.go`, `internal/platform/tray_windows.go`,
`internal/platform/tray_stub.go`, `internal/platform/lifecycle_windows.go`,
`internal/platform/lifecycle_stub.go`

**Files (edit):** `main.go` — delegate to platform package

**Depends on:** P0.1, P0.2

---

### P1.2 — Single-instance mutex

**Problem:** Double-click the .exe → two windows, two WebView2 processes, 300MB RAM.

**Implementation:** Named mutex via `golang.org/x/sys/windows` (CreateMutexW) in
`lifecycle_windows.go`, exposed through `LifecycleManager.EnsureSingleInstance()`.
On second launch: find and restore the existing window, then exit.

```go
// lifecycle_windows.go
func (m *windowsLifecycleManager) EnsureSingleInstance(appName string) (bool, error) {
    mutexName := "Global\\" + appName + "-SingleInstance"
    h, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(mutexName))
    if err != nil {
        return false, err
    }
    if windows.GetLastError() == windows.ERROR_ALREADY_EXISTS {
        // Find and restore existing window, then signal caller to exit
        return true, nil
    }
    return false, nil
}
```

**Depends on:** P1.1 (platform package must exist)

---

### P1.3 — Crash dump / panic recovery

**Problem:** Unhandled goroutine panic kills the process silently. No minidump,
no structured crash log. The window vanishes with zero explanation.

**Implementation:** `defer recover()` in `main()` that writes a timestamped
crash log + stack trace to `%APPDATA%/<app>/crashes/`. Optionally call
`MiniDumpWriteDump` via `golang.org/x/sys/windows` for a full minidump.

```go
// lifecycle_windows.go
func (m *windowsLifecycleManager) SetupCrashRecovery(logDir string) {
    // Ensure crash directory exists
    // Register global panic handler that writes minidump + stack trace
}
```

At minimum: `log.Printf` the panic + stack to a file in a known location.
The structured logging from P1.4 should also capture it.

**Depends on:** P1.1, P1.4 (needs logging)

---

### P1.4 — Structured logging (slog)

**Problem:** `log.Println("shutting down...")` to invisible stderr. No file output,
no rotation, no levels. Debugging requires console attached.

**Implementation:** `log/slog` with JSON handler. The log file path is
resolved via `platform.LogDir(appName)` from P1.8 (portable-aware).
Configurable via flags:
```
--log-level=info|debug|warn
--log-file=<auto>  (default: platform.LogDir(appName)/app.log, or stderr if no file flag)
```

In portable mode, logs go to `./logs/` next to the .exe. In installed mode,
`%APPDATA%/<app>/logs/`. The `--log-file` flag overrides auto-detection for
advanced users.

Use `lumberjack` (or a simple file rotation wrapper) for log rotation.
Set `slog.SetDefault()` in `main()` so all packages use the same logger.
Wire `wails3`'s internal logger to the same slog instance.

```go
// main.go additions
var (
    logLevel  = flag.String("log-level", "info", "Log level")
    logFile   = flag.String("log-file", "", "Log file path (default: stderr)")
)

func setupLogging() {
    var handler slog.Handler
    level := parseLevel(*logLevel)
    if *logFile != "" {
        w, _ := os.OpenFile(*logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
        handler = slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level})
    } else {
        handler = slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: level})
    }
    slog.SetDefault(slog.New(handler))
}
```

**Depends on:** P0.1, P1.8 (portable paths determine log directory)

---

### P1.5 — System tray icon

**Problem:** `systray.SetLabel("gui-template")` but no icon. Blank tray entry.

**Implementation:** Add a 256×256 PNG icon to `assets/` directory, embed with
`//go:embed`, pass to `systray.SetIcon()`. Include in NSIS installer resources.

```
assets/
  appicon.png          — embedded for tray
build/
  appicon.icon/        — already exists, used for NSIS
```

Wire through the platform `TrayManager.SetIcon()` method (P1.1).

**Depends on:** P1.1

---

### P1.6 — WebView2-absent runtime detection

**Problem:** `application.System.IsServer()` is a compile-time build tag, not
runtime detection. On Windows Server Core without WebView2, a native build
panics inside `app.Window.NewWithOptions()`.

**Implementation:** In `lifecycle_windows.go`, check for WebView2 runtime before
window creation. If absent: log a clear error, offer to open the WebView2
download page, and fall back to tray-only mode (headless operation).

```go
func (m *windowsLifecycleManager) IsWebView2Available() bool {
    // Check registry: HKLM\SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}
    // Or check for msedgewebview2.exe in the well-known path
    // Return false if not found
}
```

**Depends on:** P1.1, P1.4 (needs logging)

---

### P1.7 — Application manifest with DPI awareness + supportedOS

**Problem:** Without an embedded manifest, Windows applies DPI virtualization to
the app — it renders at 96 DPI and the OS scales it up, producing a blurry window
on high-DPI displays (any modern laptop). Additionally, without `supportedOS`
GUIDs in the manifest, Windows may apply compatibility shims (version lies,
registry virtualization) that break modern behavior.

**Implementation:** Extend the `versioninfo.json` from P0.3 to include a
`ManifestPath` pointing to a `app.manifest` file, or embed the manifest directly
via `rsrc`. The manifest must declare:

```xml
<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <application xmlns="urn:schemas-microsoft-com:asm.v3">
    <windowsSettings>
      <dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">
        PerMonitorV2
      </dpiAwareness>
      <dpiAware xmlns="http://schemas.microsoft.com/SMI/2005/WindowsSettings">
        true
      </dpiAware>
    </windowsSettings>
  </application>
  <compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1">
    <application>
      <supportedOS Id="{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}"/> <!-- Win10/11 -->
    </application>
  </compatibility>
</assembly>
```

`PerMonitorV2` tells Windows the app handles its own DPI scaling per-display.
WebView2 already handles this correctly, but the OS doesn't know that unless
the manifest declares it. Without it, you get the blurry 96-DPI → scaled-up
rendering.

Wire into the build: `versioninfo.json` → `goversioninfo` reads `ManifestPath`
and embeds both VERSIONINFO and the manifest into `rsrc_windows_amd64.syso`
which `go build` automatically links.

**Files:** `app.manifest` (new), `versioninfo.json` (add `ManifestPath` field),
`main.go` (`//go:generate` already added in P0.3)

**Depends on:** P0.3 (goversioninfo setup)

---

### P1.8 — Portable mode path resolution

**Problem:** Every path decision in the app (config, logs, databases, crash
dumps) currently assumes `%APPDATA%/<app>/`. This breaks for portable
deployments where the user expects everything next to the .exe — Dropbox
folder, USB stick, Downloads directory, network share. A companion app should
support both models without recompilation.

**Implementation:** Auto-detect portable mode with a simple sentinel file:

```go
// internal/platform/paths.go
package platform

import (
    "os"
    "path/filepath"
)

// DataDir resolves the base directory for all app data (config, logs, DBs).
// If a .portable file exists next to the executable, or if the executable
// lives in a non-standard location (not Program Files), use the exe directory.
// Otherwise, use %APPDATA%/<appName>.
func DataDir(appName string) string {
    exe, _ := os.Executable()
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
        return exeDir // fallback
    }
    return filepath.Join(appData, appName)
}

func ConfigDir(appName string) string  { return DataDir(appName) }
func LogDir(appName string) string     { return filepath.Join(DataDir(appName), "logs") }
func CrashDir(appName string) string   { return filepath.Join(DataDir(appName), "crashes") }
func DatabasePath(appName string) string { return filepath.Join(DataDir(appName), "data.db") }
```

This single function becomes the single source of truth for all path decisions.
Every package that writes to disk calls `platform.DataDir()` or one of the
typed helpers. The `.portable` sentinel file is intentionally empty — its
existence is the signal. The bootstrap.sh should create it by default (a
template user who wants installed mode deletes the file and rebuilds).

**Test strategy:** Table-driven test that creates temp dirs, places a `.portable`
file (or not), and verifies `DataDir` returns the correct path. Cross-platform
stub returns `./data` for non-Windows.

**Files:** `internal/platform/paths.go` (new), `internal/platform/paths_test.go` (new),
`internal/platform/paths_stub.go` (new — Linux/macOS stub)

**Depends on:** P1.1 (platform package must exist)

---

### P1.9 — WebView2 host process sharing strategy

**Problem:** This is a template for building multiple companion apps. A user
might run 3-5 apps built from this template simultaneously. Each app spawns
its own WebView2 browser process tree. At ~40-60MB per WebView2 host (shared
memory across all instances of the *same* app, but NOT across *different* apps
unless they share a user data folder), a fleet of 5 companion apps could use
200-300MB of WebView2 overhead alone.

**What to implement (Phase 1 — document, don't fix):**

1. **Document the behavior:** Add a section to ARCHITECTURE.md explaining that
   each app gets its own WebView2 runtime. Memory is ~120-150MB with window open,
   ~5MB tray-only. Multiple apps multiply this linearly.

2. **User data folder isolation:** Confirm that each app uses a unique
   `WebView2UserDataFolder` (derived from app name) so browser state doesn't
   collide. This is the Wails v3 default but should be explicit.

3. **Shared data folder (documented tradeoff):** If a user wants to share a
   WebView2 runtime across multiple apps, they can set a common user data folder.
   This reduces memory (one browser process tree) but means: (a) all apps share
   cookies/localStorage, (b) browser crashes take down all apps, (c) WebView2
   version conflicts if apps ship different runtimes. Document this as an
   advanced configuration, not enabled by default. The platform layer should
   expose a `WebView2UserDataFolder()` override point.

**Long-term (Phase 7+):** If the template evolves into a framework (see
Extrapolation → Plugin System), a single host process could manage multiple
"applets" within one WebView2 environment — each applet is a separate
`ICoreWebView2` instance sharing the same environment. This is the Electron
`BrowserView` model. Not for now, but the platform abstraction in P1.1 should
not preclude it.

**Files:** `docs/agents/ARCHITECTURE.md` (add memory/multi-instance section),
`internal/platform/lifecycle_windows.go` (add `WebView2UserDataFolder` override
point — a no-op for now)

**Depends on:** P1.1

---

## Phase 2: Production Infrastructure

These are the things every real Windows desktop app needs. They depend on
the platform layer from Phase 1.

### P2.1 — Config file support (portable-aware)

**Problem:** Only configuration is `COMPANION_API_URL` env var. No user
preferences, no persisted state, no settings UI foundation.

**Implementation:** The config path is determined by `platform.ConfigDir(appName)`
from P1.8 — which auto-detects portable mode via `.portable` sentinel file.
No hardcoded `%APPDATA%` anywhere. TOML config using `github.com/BurntSushi/toml`.
Core package at `internal/core/config/`:

```go
// internal/core/config/config.go
type AppConfig struct {
    APIBaseURL string `toml:"api_base_url"`
    AutoStart  bool   `toml:"auto_start"`
    LogLevel   string `toml:"log_level"`
    // extendable by consuming apps
}

func Load(path string) (*AppConfig, error) { ... }
func Save(path string, cfg *AppConfig) error { ... }
```

The caller resolves the path via `platform.ConfigDir(appName) + "/config.toml"`.
In portable mode, the config file sits next to the .exe (`.db` files, logs,
everything). In installed mode, it's under `%APPDATA%/<app>/config.toml`.

This also lays groundwork for the Phase 3 ConfigService vertical slice.

**Depends on:** P1.8 (portable path resolution), P1.4 (logs config load errors)

---

### P2.2 — Auto-start / login-item registration

**Problem:** "Companion app" that doesn't start with the session is a launch-once utility.

**Implementation:** `--install-autostart` / `--remove-autostart` CLI flags that
write/remove a registry key at `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`.
Expose as a tray menu toggle ("Start with Windows"). Reads from config (P2.1).

```
// platform/lifecycle_windows.go
func (m *windowsLifecycleManager) SetAutoStart(enabled bool, appPath string) error {
    key := `Software\Microsoft\Windows\CurrentVersion\Run`
    if enabled {
        return registry.SetKeyValue(key, appName, appPath)
    }
    return registry.DeleteKeyValue(key, appName)
}
```

**Depends on:** P1.1, P2.1

---

### P2.3 — Auto-update skeleton

**Problem:** No update mechanism. Shipped apps never get patched.

**Implementation:** Start with a manual check — tray menu item "Check for Updates"
that queries a GitHub releases API endpoint and notifies the user when a new
version is available. Full auto-download/apply (Squirrel.Windows or MSIX App
Installer) is Phase 6 material, but the skeleton (update check + notification)
should exist early.

```
internal/core/update/
  checker.go    — CheckForUpdate(currentVersion, feedURL) → (UpdateInfo, error)
```

Config (P2.1) stores the update feed URL and last-check timestamp.

**Depends on:** P2.1, P1.4

---

### P2.4 — Error type sentinels (core → UI severity)

**Problem:** The UI can't distinguish "server is dead" from "server returned garbage."
Both show the raw error string.

**Implementation:** Define error sentinels in `internal/core/health/`:

```go
var (
    ErrEndpointUnreachable = errors.New("endpoint unreachable")
    ErrInvalidResponse     = errors.New("invalid response")
    ErrTimeout             = errors.New("request timeout")
)
```

The bridge maps these to the DTO (or the frontend checks error type via
the Promise rejection message). The UI can then show different UX:
- "Server is down" (red, connection icon)
- "Server returned unexpected response" (yellow, warning icon)

**Depends on:** P0.1 (bridge contract must be clean first)

---

## Phase 3: Second Vertical Slice

The architecture exists to support multiple services. Prove it works by
adding a second one that genuinely exercises the bridge transformation.

### P3.1 — ConfigService (core + tests)

**What:** A service that reads/writes JSON settings to a local file.
This is a real feature every desktop app needs, not a toy.

```
internal/core/config/
  service.go       — ConfigManager { Load(), Save(), Get(), Set() }
  service_test.go  — table-driven: read, write, missing file, corrupt JSON,
                     concurrent read/write, atomic write (write-then-rename)
```

Uses the config path from P2.1. Pure Go, zero Wails imports. Injectable `*os.File`
or `io.ReadWriter` for testing against `os.WriteFile` / temp dirs.

**Depends on:** P2.1 (needs the config path conventions)

---

### P3.2 — Real bridge transformation

**Problem:** Current bridge is a field-for-field rename. The architecture's value
proposition ("protect TS bindings from core refactors") is unproven.

**What:** The ConfigService's core domain type and DTO should diverge meaningfully:

```go
// internal/core/config/service.go — domain type
type Settings struct {
    APIBaseURL    string
    AutoStart     bool
    PollInterval  time.Duration
    Theme         string   // "light" | "dark" | "system"
    LastModified  time.Time
}

// internal/bridge/dto.go — wire type
type SettingsDTO struct {
    APIBaseURL   string `json:"apiBaseUrl"`
    AutoStart    bool   `json:"autoStart"`
    PollInterval int64  `json:"pollIntervalMs"`  // time.Duration → milliseconds
    Theme        string `json:"theme"`
    // LastModified intentionally excluded — UI doesn't need it
}
```

This demonstrates: field exclusion, type coercion (Duration→ms), field renaming,
and the bridge's reason for existing.

**Depends on:** P3.1

---

### P3.3 — Settings UI page

**What:** A React component at `frontend/src/features/settings/` that displays
and edits the settings from ConfigService. Exercises the full stack:
React → Wails bridge → Go core → local filesystem → back.

Navigation between Health and Settings pages (simple tab bar or sidebar).
This validates the multi-service architecture.

```
frontend/src/features/settings/
  SettingsPage.tsx        — form with API URL, auto-start toggle, theme selector
  SettingsPage.test.tsx   — Vitest tests: render, load, save, validation errors
```

**Depends on:** P3.2

---

## Phase 4: Verification Strengthening

Close the remaining gaps in the verify gate and CI pipeline.

### P4.1 — go test -race in CI

Add `go test -race -count=1 ./internal/...` to CI on `ubuntu-latest`.
Add a `task:go:race` to Taskfile.yml that conditionally runs on platforms
with CGO support (Linux CI, macOS CI, Windows with CGO toolchain installed).

**Depends on:** P3.x (more concurrent code to test)

---

### P4.2 — E2E tests for both vertical slices

Replace the smoke-only E2E tests with actual feature tests:

- **Health E2E:** Start server-mode binary, click "Check Health", verify
  status/error/latency appears in DOM. Requires a mock health endpoint in
  the server-mode binary or a companion mock HTTP server.
- **Settings E2E:** Start server-mode binary, navigate to Settings, change
  API URL, save, reload, verify the setting persisted.
- **SPA routing E2E:** Navigate between Health and Settings pages, verify
  each renders without full page reload.

**Depends on:** P3.3 (needs settings page)

---

### P4.3 — Formatting + static analysis gates

Add to `verify` task and CI:

| Check | Tool |
|-------|------|
| Go formatting | `gofmt -d .` (fail on diff) |
| Go static analysis | `staticcheck ./...` or `golangci-lint run` |
| TS formatting | `npx prettier --check src/` |
| Go vulnerabilities | `govulncheck ./...` |

**Depends on:** Phase 0-3 (code must be clean)

---

### P4.4 — Benchmarks + bundle-size enforcement

- Go: `BenchmarkClientCheck` and `BenchmarkConfigLoad` in `_test.go` files.
- CI: check that benchmark results don't regress >10%.
- CI: check frontend `dist/assets/*.js` total < 200KB gzipped.

**Depends on:** P3.x (needs real code to benchmark)

---

## Phase 5: Developer Experience

Make the template usable by humans, not just AI agents and Go+React experts.

### P5.1 — Human-readable GETTING_STARTED.md

Write a 2-page guide:
- What the template gives you (and what you delete)
- Prerequisites explained in plain terms (not just a list of versions)
- Step-by-step: clone → bootstrap → verify → first feature
- "I just want a tray app that polls an API — what's the minimum I keep?"
- "I want to add a second service — here's the recipe"
- Common pitfalls (WebView2 not installed, CGO not available, etc.)

**Depends on:** Phase 0-2 (docs should describe reality)

---

### P5.2 — bootstrap.sh cross-platform fixes

- Replace `sed -i.bak` with `perl -pi -e` (portable across GNU sed, BSD sed, macOS).
- Add cleanup of build artifacts (`changeme.exe`, `coverage.out`, `bin/`).
- Update `playwright.config.ts` binary name during placeholder replacement.
- Offer `git init` if the clone wasn't from a template fork.

**Depends on:** nothing (can be done anytime)

---

### P5.3 — Honest README

Replace "Lightweight Wails v3 desktop app framework" with something accurate:

> **gui-template** — Wails v3 desktop app skeleton (Go backend + React UI).
> Modern web-tech stack with system tray support. ~10MB Go process +
> WebView2 runtime (~120MB with window open, ~5MB tray-only background).

Include the memory numbers. Own the tradeoff. The "lightweight" mode is
tray-only background operation — sell that as the real use case.

**Depends on:** Phase 1 (platform layer makes tray-only mode real)

---

### P5.4 — AGENTS.md human-reader preamble

Add a 3-sentence block at the top:

> **For humans:** This template uses a 3-layer Go architecture (core → bridge
> → platform) with React UI. You can ignore the subagent workflow section —
> it's for teams using AI coding assistants. Read ARCHITECTURE.md for the
> layer rules, then see GETTING_STARTED.md to begin.

Move the agent-specific workflow (subagent write-ownership matrix, ticket
template) into `docs/agents/` and keep the human path in README.

**Depends on:** P5.1, P5.3

---

## Phase 6: Edge Cases & Final Polish

The long tail. These are individually low-impact but collectively turn a
skeleton into something you'd ship.

### P6.1 — Remaining TEST-PLAN gaps

From the consolidated audit, the TEST-PLAN items still unfixed:

| ID | Item | Effort |
|----|------|--------|
| TP-4.1 | Idempotency test (two sequential calls) | Trivial |
| TP-4.2 | Connection keep-alive verification | Low |
| TP-4.3 | Redirect loop test | Low |
| TP-4.4 | TLS expired certificate test | Low |
| TP-10.1 | Upstream crash mid-request test | Low |
| TP-10.2 | Host header injection test | Trivial |
| TP-14.1 | Go benchmark tests | Low |
| TP-14.2 | Frontend bundle-size check | Trivial |
| TP-6.3 | File descriptor leak test | Medium (platform-specific) |

### P6.2 — CI runs tests on Windows

Currently `build-windows` job only builds + packages. Add `test:go` and
`test:frontend` steps to catch Windows-specific issues (path separators,
line endings, case sensitivity).

### P6.3 — Code signing documentation

Document the code-signing pipeline: Azure Key Vault or hardware token,
`signtool.exe` invocation, CI integration. Don't implement (that's
org-specific) but provide the template.

### P6.4 — Installer smoke test in CI

Add CI step that:
1. Runs the NSIS installer silently
2. Verifies the EXE exists at the install path
3. Runs the uninstaller silently
4. Verifies cleanup

Hard to automate on GitHub Actions (requires admin), but document the
manual verification procedure at minimum.

---

## Extrapolation: Beyond the Roadmap

What naturally follows once the foundation is solid? These aren't on the
roadmap yet — they're "Phase 7+" candidates that the architecture enables.

### Notification System
- Windows toast notifications via `windows.Data.Xml.Dom.XmlDocument` and
  `ToastNotificationManager` (exposed through platform layer).
- Bridge: `NotificationService` that the Go side can call to push
  notifications to the UI.
- Use case: "API health check failed → toast notification."

### Hotkey / Global Shortcut Support
- Register global hotkeys via `RegisterHotKey` in the platform layer.
- Show/hide window, trigger health check, open settings.
- Bridge: `HotkeyService` that the UI can subscribe to.

### Multi-Window Management
- P1.1's platform layer already abstracts window lifecycle.
- Extend to support: main window, settings window, about dialog.
- Platform handles Z-order, minimize-to-tray, restore.

### Offline / Cache Layer
- `internal/core/cache/` — local SQLite or BoltDB for offline operation.
- When the companion API is unreachable, serve cached data.
- Bridge: `CacheService` with staleness TTL.

### Plugin System (Go-side)
- If the template is meant to be a framework, allow consuming apps to
  register their own services via a `ServiceRegistry` interface.
- `main.go` becomes: `app := framework.New(opts); app.Register(myService)`
- This is what turns "a template you copy" into "a framework you import."

### System Tray Metrics / Dashboard
- CPU, memory, network usage of the host machine.
- Exposed through platform layer (`internal/platform/metrics_windows.go`).
- Bridge: `MetricsService` with polled DTOs for a dashboard UI.
- This is the kind of feature that justifies "companion app."

---

## Effort Estimates

| Phase | Title | Est. Hours | Cumulative |
|-------|-------|-----------|------------|
| 0 | Bug fixes + VERSIONINFO | 2-3h | 3h |
| 1 | Platform layer (9 items) | 12-16h | 19h |
| 2 | Production infrastructure | 6-8h | 27h |
| 3 | Second vertical slice | 8-10h | 37h |
| 4 | Verification strengthening | 4-6h | 43h |
| 5 | Developer experience | 4-6h | 49h |
| 6 | Edge cases & polish | 6-8h | 57h |

**Total: ~55 hours** to go from "well-tested architecture skeleton" to
"template a Windows dev would actually use."

---

## Phase 0 & 1 could be a single sprint. Phase 0 fixes the bugs and adds
VERSIONINFO. Phase 1 builds the platform layer (9 items) — the real third
layer with single-instance safety, crash recovery, structured logging, DPI
awareness, portable mode, tray icon, WebView2 detection, and multi-instance
strategy. After Phase 1, the template has the minimum for a real Windows app
that can be deployed portable or installed. Phase 2+ adds the polish that
makes it feel complete.
