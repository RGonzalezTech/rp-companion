# Architecture & Subagent Write-Ownership Rules

## Dependency Direction (Strictly One-Way)

```text
frontend/src/features/*  ──▶  frontend/bindings/* (generated)
                                      │
                                      ▼
                             internal/bridge/*  (Wails v3 services + DTOs)
                                      │
                         ┌────────────┴────────────┐
                         ▼                         ▼
                internal/core/*           internal/platform/*
               (pure Go, 0 Wails)        (OS adapters + stubs)
```

## Layer Invariants
1. **`internal/core/`**:
   - **MUST NOT** import `github.com/wailsapp/wails/v3/...`.
   - All external HTTP/WebSocket API clients accept an injectable base URL or `*http.Client` so unit tests run deterministically against `net/http/httptest` with zero live internet calls.
   - **`internal/core/db/`** — Migration files under `migrations/` are embedded at build time via `//go:embed`. The migration engine (`migrate.go`) applies them timestamp-ordered inside a transaction, tracked by the `schema_migrations` table. Never reorder, rename, or delete a committed migration file — only add new ones.
2. **`internal/platform/`**:
   - Defines plain Go interfaces (`TrayManager`, `LifecycleManager`) in `platform.go`.
   - Live OS state uses a port + adapter pattern: the bridge declares a small interface (`HotkeyBinder`, `WindowPinner`), `internal/platform` implements it, and `main.go` injects the implementation via `SetHotkeyBinder` / `SetWindowPinner` (marked `//wails:ignore` so they stay off the TS surface).
   - Windows-specific implementations live in `*_windows.go` (`//go:build windows && !server`).
   - Headless/cross-platform fallbacks live in `*_stub.go` (`//go:build server || !windows`).
3. **`internal/bridge/`**:
   - Thin adapter layer only — **no business logic**.
   - Exposes explicit DTO structs (`dto.go`) so external API schema changes never break TypeScript bindings directly.
   - Returns `(DTO, error)` so Wails automatically surfaces typed errors as rejected Promises in TypeScript.
4. **`frontend/bindings/`**:
   - **Generated artifact.** Committed to Git for CI drift detection, never hand-edited.
5. **`frontend/src/features/<slice>/`**:
   - Each feature owns its own components, hooks, and `*.test.tsx` unit tests.
   - Calls Go services through `frontend/src/lib/api-adapter.ts` so Vitest can mock backend responses cleanly.

## Subagent Write-Ownership Matrix

| Subagent Role | Allowed Write Paths | Forbidden Paths | Verification Command |
| :--- | :--- | :--- | :--- |
| **Contract Agent** | `internal/bridge/**`, `frontend/bindings/**` (via CLI) | `internal/core/**`, `frontend/src/**` | `wails3 task check:bindings` |
| **Core/API Agent** | `internal/core/**`, `cmd/**` | `internal/bridge/**`, `frontend/**` | `go test -race ./internal/core/...` |
| **Platform Agent** | `internal/platform/**`, `main.go` | `internal/core/**`, `frontend/**` | `go test -race ./internal/platform/...` |
| **UI Feature Agent** | `frontend/src/features/<slice>/**`, `frontend/src/lib/**` | `internal/**`, `frontend/bindings/**` | `wails3 task test:frontend` |
| **E2E/QA Agent** | `tests/e2e/**`, `playwright.config.ts` | `internal/**`, `frontend/src/**` | `wails3 task test:e2e` |

## WebView2 Memory & Multi-Instance Strategy

### Per-App Footprint

| State | Memory |
|-------|--------|
| Go process (tray-only, no window) | ~5 MB |
| Go + WebView2 (window open, one app) | ~120-150 MB |
| Go + WebView2 (window closed, tray active) | ~10-15 MB (WebView2 shared memory persists) |

Each app built from this template gets its own WebView2 runtime with a unique
user data folder derived from the app name. Multiple apps multiply memory
linearly — 3 companion apps with windows open use ~400 MB combined.

### User Data Folder Isolation

Wails v3 assigns each app a unique `WebView2UserDataFolder` based on the app
name. This keeps cookies, localStorage, and browser cache isolated per app.
The platform layer exposes this path via `LifecycleManager` for apps that
need to share state across restarts.

### Shared Data Folder (Advanced)

Users who run many companion apps can set a common WebView2 user data folder
to share one browser process tree. This reduces memory (~60-80 MB shared
across all apps) but trades off:

- **Shared state:** All apps share cookies and localStorage — a session token
  in one app is readable by all others.
- **Coupled crashes:** A browser process crash takes down every app sharing
  that data folder.
- **Version lock:** All apps must ship the same WebView2 runtime version.

This is NOT enabled by default. The platform `LifecycleManager` exposes a
`WebView2UserDataFolder()` method consumers can override.

### Future: Single-Host Multi-Applet Model

If the template evolves into a framework (see `ROADMAP.md` → Extrapolation),
a single host process could manage multiple "applets" as separate
`ICoreWebView2` instances sharing one WebView2 environment — similar to
Electron's `BrowserView`. Memory would scale sub-linearly with app count.
This is Phase 7+ material and requires the platform abstractions to support
it without breaking existing single-app consumers.

## Companion-App RAM Strategy (Windows WebView2)
WebView2 uses ~120–150 MB of private RAM while a window is open, but the bare Go process uses only a few MB. For a companion app running alongside heavy software:
- Keep the Go service + system tray alive in the background.
- On window close, hide or destroy the WebView window (rather than quitting the app) so WebView2 helper processes reclaim memory when the user isn't actively looking at the UI.
- Recreate/show the window instantaneously from the tray icon or global hotkey.
