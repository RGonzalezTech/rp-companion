# Changelog

All notable changes to gui-template will be documented in this file.

## [0.1.0] — Unreleased

### Added
- Wails v3 3-layer architecture (core → bridge → platform)
- React TypeScript frontend with Vite + Vitest
- HealthService vertical slice (HTTP health check with error sentinels)
- ConfigService vertical slice (TOML config with atomic writes)
- Settings UI page with full-stack integration
- System tray with single-instance locking
- Portable mode via `.portable` sentinel file
- Structured logging (slog) with `--log-level` and `--log-file` flags
- Crash recovery with timestamped stack traces
- WebView2 runtime detection with graceful fallback
- Auto-start registration via Windows registry
- Auto-update skeleton (`internal/core/update/`)
- Cross-platform build tags (`windows && !server` / `server || !windows`)
- CI pipeline: Go tests, race detector, coverage gate, npm audit, govulncheck, E2E
- Release pipeline: Windows NSIS, Linux AppImage, macOS .app bundle
- Bootstrap script (`bootstrap.sh`) for one-command personalization
- AI agent documentation (AGENTS.md, ARCHITECTURE.md, WAILS_V3_RULES.md)
- DPI-aware application manifest (PerMonitorV2)
- Windows VERSIONINFO resource embedding

### Changed
- Bridge returns zero-valued DTO on error (P0.1 contract fix)
- README framing updated from "Lightweight" to "Modern web-tech"
- GETTING_STARTED clarifies prerequisites and time expectations

### Fixed
- Fresh-clone verify gate: `frontend/dist` embed target exists, local `tsc` binary used
- WebView2 runtime checked at startup before window creation
- AGENTS.md Phase 0 detection uses `module changeme` check, not file existence
- macOS compatibility: `bootstrap.sh` uses `perl` instead of `sed -i.bak`
- App title placeholder included in bootstrap replacement list
