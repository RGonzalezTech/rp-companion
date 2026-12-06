# Changelog

All notable changes to RP Companion will be documented in this file.

## [0.1.0] — 2025-12-05

### Added

- Character CRUD with voice examples (before/after pairs) and auto-generate
  via LLM
- LLM translation via OpenAI-compatible API (OpenRouter, OpenAI, Ollama,
  Custom)
- Emote mode (`/em` prefix handling for `/me` narration in WoW)
- 8 quick-phrase buttons per character
- Translation history (last 50 entries, double-click to copy)
- Global hotkey to summon window (configurable, default `Ctrl+Shift+T`)
- Always-on-top toggle
- Settings panel with LLM provider config (preset dropdown + Custom)
- Dark fantasy theme with gold accents
- SQLite database with schema migrations
- Clipboard integration (auto-copy on translate)
- System tray with single-instance locking
- Portable mode via `.portable` sentinel file
- Structured logging (`slog`)
- Crash recovery with timestamped stack traces
- Platform layer: clipboard, hotkey, window flags, tray, lifecycle
- CI pipeline: Go tests, frontend tests, binding drift check, govulncheck
- Subagent-driven development workflow (`AGENTS.md`)
