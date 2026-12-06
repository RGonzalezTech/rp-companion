# RP Companion — Design Doc

## Intent

A desktop companion app for WoW roleplayers. Type a short chat message, pick your character, and the app rewrites it in that character's voice via an LLM, then copies the result to clipboard. Runs alongside WoW in a separate window with a global hotkey to summon it.

## Goals

- Character CRUD with voice examples (before/after pairs) and auto-generate
- LLM translation with emote mode (`/em` prefix handling)
- Flexible LLM provider config (OpenAI-compatible: OpenAI, OpenRouter, Ollama, custom)
- 8 quick-phrase buttons per character
- Translation history (last 50, double-click to copy)
- Global hotkey to summon window (configurable)
- Always-on-top toggle
- Modern dark UI with WoW-themed display font

## Non-Goals

- No in-game UI, no multiplayer, no cloud sync
- No model selection in main UI (settings only)
- No batch translation, no undo, no import/export
- No speech-to-text or text-to-speech
- No per-character LLM config (global only for v1)

## Anti-Goals

- The app must NOT feel like a developer tool — settings panels should be approachable for non-technical users
- The LLM layer must NOT hardcode any single provider

## Constraints

- Built on gui-template (Wails v3, Go 1.26+, React TS, 3-layer architecture)
- Must pass `wails3 task verify` (Go tests, frontend tests, binding drift, govulncheck)
- SQLite via `modernc.org/sqlite` (pure Go, no CGO)
- LLM via `github.com/sashabaranov/go-openai` (OpenAI-compatible wire format)
- Windows primary target (WebView2); cross-platform stubs maintained

## Approaches

### LLM Provider Abstraction

**Chosen: Single library, provider-agnostic config.** `go-openai` speaks the OpenAI Chat Completions wire format, which is the de facto standard. OpenAI, OpenRouter, Ollama, DeepSeek, Groq, vLLM, together.ai, and most local inference servers all speak it. The settings UI shows a provider preset dropdown that auto-fills the base URL; the user can override it. The Go layer receives (BaseURL, APIKey, Model) and calls `go-openai` — no provider-specific code paths.

**Alternative: Multi-library abstraction** (go-llm, gollm, langchaingo). Each wraps multiple provider SDKs behind a common interface. More dependencies, more surface area for breakage, and the only provider that doesn't speak OpenAI-compatible is native Anthropic — which is available through OpenRouter anyway. Rejected as over-engineered for our needs.

**Alternative: OpenRouter-only.** Simpler but locks users into one intermediary. Rejected per user's explicit request for flexibility.

### Aesthetic

**Chosen: Modern dark base + WoW display font.** Charcoal backgrounds, clean cards, Inter for body text, a free Warcraft-inspired TTF (LifeCraft or similar) bundled for headings and character names. Warm gold (#c9a84c) accent color. No literal parchment textures — clean and readable with just enough fantasy flavor.

### Settings UX

A slide-out panel or modal accessible from a gear icon. Provider preset dropdown auto-fills base URL. API key field is password-masked with a "Test Connection" button. Model name with recently-used suggestions. Temperature slider. Max tokens number input. All persisted to TOML config via the existing `internal/core/config/` pattern.

## Architecture Mapping

```
Spec Feature              → Template Layer
─────────────────────────────────────────────
Character CRUD            → core/characters/ (SQLite) → bridge/ → features/characters/
Voice Examples            → core/characters/           → bridge/ → features/characters/
LLM Translation           → core/llm/ (go-openai)      → bridge/ → features/translate/
Quick Phrases             → core/quickphrases/         → bridge/ → features/translate/
Translation History       → core/history/              → bridge/ → features/history/
Settings (hotkey, AOT)    → core/config/ (extend)      → bridge/ → features/settings/
LLM Provider Config       → core/config/ (extend)      → bridge/ → features/settings/
API Key Check (startup)   → core/llm/ + main.go
Global Hotkey             → platform/ (new Windows impl)
Always-on-Top             → platform/ (window flag)
Clipboard                 → platform/ (Windows clipboard)
```

## Data Model (SQLite)

```
characters:       id, name, race, class, backstory, notes
voice_examples:   id, character_id (FK cascade), before_text, after_text
quick_phrases:    id, character_id (FK cascade), label, phrase, sort_order
translations:     id, character_id (FK set null), original_text, translated_text, created_at
```

## Config Extensions (TOML)

Added to existing AppConfig:
- `llm_provider` (string, default "openrouter")
- `llm_base_url` (string)
- `llm_api_key` (string)
- `llm_model` (string)
- `llm_temperature` (float, default 0.7)
- `llm_max_tokens` (int, default 256)
- `hotkey` (string, default "Ctrl+Shift+T")
- `always_on_top` (bool, default false)
