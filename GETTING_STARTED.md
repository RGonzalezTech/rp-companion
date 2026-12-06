# Getting Started — GUI Template

This is a Wails v3 desktop app skeleton for building complex companion
apps with beautiful React UIs and solid Go backends. It is NOT a
minimal tray utility — if you want a 30-line main.go, use `walk` or
raw Win32. If you're building a production desktop app where the UI
matters, keep reading.

## What You Get

After cloning and bootstrapping:

- **Go backend** with three-layer architecture: core (business logic) →
  bridge (Wails services) → platform (OS integration)
- **React frontend** with TypeScript, Vitest tests, and generated
  type-safe bindings to Go services
- **System tray** with single-instance locking, crash recovery, and
  portable mode support
- **Two vertical slices** to learn from: HealthService (HTTP health
  check) + ConfigService (settings persistence)
- **CI pipeline** with cross-compilation, coverage gates, npm audit,
  and binary size checks
- **Subagent-driven development** workflow for teams using AI coding
  agents

## Prerequisites

| Tool | Why You Need It | Install |
|------|-----------------|---------|
| Go 1.26+ | Your executable — handles HTTP, tray, and OS integration | `winget install GoLang.Go` |
| Node 20+ | Your UI build toolchain — React, Vite, Vitest | `winget install OpenJS.NodeJS` |
| Wails v3 CLI | Generates TypeScript bindings from Go structs | `go install github.com/wailsapp/wails/v3/cmd/wails3@latest` |
| govulncheck | Security scanning in verify gate | `go install golang.org/x/vuln/cmd/govulncheck@latest` |

## Quick Start (5 minutes with prerequisites installed)

```bash
# Clone the template
git clone https://github.com/RGonzalezTech/gui-template my-app
cd my-app

# Bootstrap (replaces placeholders, regenerates bindings, installs deps)
./bootstrap.sh my-app github.com/me/my-app

# Verify everything works
wails3 task verify

# Start dev mode (hot reload)
wails3 dev
```

## What to Delete

After bootstrapping, you'll want to customize:

| File/Dir | What to Do |
|----------|------------|
| `internal/core/health/` | Replace with your first API client |
| `internal/core/config/` | Extend with your app's settings |
| `internal/bridge/dto.go` | Replace DTOs with your wire contracts |
| `frontend/src/features/health/` | Replace with your first UI feature |
| `frontend/src/features/settings/` | Customize settings form |
| `build/appicon.png` and `assets/appicon.png` | Replace with your app icon (256×256 PNG). Wails uses `build/appicon.png` at compile time. |
| `build/windows/info.json` | Set your company name, description, version |

## What to Keep

- `internal/platform/` — tray, lifecycle, paths, logging (rarely changes)
- `main.go` — app wiring (customize services, not structure)
- `Taskfile.yml` / `.github/workflows/ci.yml` — verification gates
- `docs/agents/ARCHITECTURE.md` — layer rules (read once, then ignore)

## Common Pitfalls

**WebView2 not found.** Run the Evergreen installer:
https://developer.microsoft.com/microsoft-edge/webview2/

**Race detector fails on Windows.** `-race` requires CGO. Install
gcc via MSYS2 or use `wails3 task build:server` to test without it.

**Bindings are stale after DTO changes.** Run:
```bash
wails3 generate bindings -ts -i -clean
```
Then commit the generated files.

**Portable mode (`.db` files next to .exe).** Create an empty
`.portable` file next to the binary. Delete it for installed mode
(`%APPDATA%` paths).

**govulncheck not found.** The `wails3 task verify` command runs
`govulncheck ./...` for vulnerability scanning. Install it with:
```bash
go install golang.org/x/vuln/cmd/govulncheck@latest
```
