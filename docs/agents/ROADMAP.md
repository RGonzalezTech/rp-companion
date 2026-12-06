# RP Companion — Roadmap

A Wails v3 desktop app for WoW roleplayers. Type a short chat message, pick your character, and the app rewrites it in that character's voice via an LLM, then copies the result to your clipboard.

---

## v0.1.0 (Current) — Released 2025-12-05

All 12 implementation tasks complete. This is a finished, working desktop app.

### Character Management
- CRUD with name, race, class, backstory, notes, and voice examples
- Voice examples as before/after pairs (the core quality lever)
- Auto-generate voice examples via LLM from race/class/backstory

### Translation
- LLM-powered rewrite into character voice
- Emote mode: `/em`, `/e`, `/me` prefix triggers third-person narration
- System prompt built from character profile + voice examples
- WoW game codes (%t, %f, %n) preserved through translation
- Single-click copy to clipboard (with "Copied!" feedback)

### LLM Provider Support
- Multi-provider via OpenAI-compatible API
- Preset dropdown: OpenRouter, OpenAI, Ollama, Custom
- Model selection in Settings UI
- 30s timeout with clear error messages (missing key, HTTP errors, timeout, network)

### Quick Phrases
- 8 configurable one-click buttons per character
- Right-click context menu for edit/delete
- Auto-translate on click

### Translation History
- Last 50 entries, newest first
- Double-click to copy translated text

### Window & Platform
- Global hotkey (configurable, default Ctrl+Shift+T)
- Always-on-top toggle
- Dark fantasy theme with gold accents
- System tray icon
- Portable mode (`.portable` sentinel file)
- Single-instance enforcement
- Crash recovery with minidump
- DPI-aware manifest (PerMonitorV2)

### Tech Stack
- Go 1.26+, Wails v3.1, React 18 + TypeScript
- SQLite via modernc.org/sqlite (pure Go, no CGO)
- LLM via github.com/sashabaranov/go-openai
- TOML config, structured logging (slog), system tray

---

## v0.2.0 (Planned)

| Feature | Description |
|---|---|
| **Per-character LLM config** | Different model/provider per character (e.g. DeepSeek for a dwarf, Claude for an elf) |
| **Import/export characters** | JSON export/import for sharing character profiles |
| **Additional themes** | Light mode, high-contrast mode |
| **Linux support** | Server mode + GTK, matching the existing cross-platform stubs |
| **Translation undo** | Undo last translation (revert clipboard + history entry) |

---

## v0.3.0 (Ideas — Stretch Goals)

| Idea | Description |
|---|---|
| **In-game overlay** | Transparent click-through window positioned over WoW |
| **WoW macro integration** | Generate `/s` or `/em` macros from quick phrases |
| **Batch translation** | Translate multiple phrases at once |
| **Sound effects** | Class-specific chime on successful translation |

---

## Non-Goals

RP Companion is intentionally scoped. These are things it will **not** do:

- **In-game addon/UI injection** — This is a separate desktop window, not a WoW addon
- **Multiplayer/collaboration** — Single-user tool
- **Account system or cloud sync** — Fully local, no server
- **Speech-to-text or text-to-speech** — Text-only workflow
- **Mobile app** — Desktop only (Windows, with Linux planned)
