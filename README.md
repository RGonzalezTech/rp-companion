# RP Companion

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go 1.26+](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go)](https://go.dev)
[![React 18](https://img.shields.io/badge/React-18-61DAFB?logo=react)](https://react.dev)
[![Wails v3](https://img.shields.io/badge/Wails-v3-DF0000?logo=wails)](https://wails.io)
[![Platform](https://img.shields.io/badge/platform-Windows-0078D6?logo=windows)](https://github.com/RGonzalezTech/rp-companion)

A Wails v3 desktop companion app that translates WoW chat messages through
an LLM into your character's voice — so you stay in-character without slowing
down. Type, translate, paste. That's it.

> **Platform:** Windows is the only supported platform — I only play on
> Windows, so that's where the love goes. Linux and macOS builds exist but
> native hotkeys, clipboard, and tray are stubs. If you need another platform,
> go poke the [Linux](https://github.com/RGonzalezTech/rp-companion/issues/26)
> or [macOS](https://github.com/RGonzalezTech/rp-companion/issues/25) issue.
> PRs welcome — I just can't test 'em.

## Demo

https://github.com/user-attachments/assets/1b5658b4-a9a0-4548-b387-0ecaebbf22af

> 🌐 **[RP Companion Website](https://sites.google.com/view/wow-rp-companion/full-page-embed)** — overview, screenshots, and a full walkthrough

## Bring Your Own Key — 100% Free

RP Companion is completely free and open source. There are no middleman
servers, no subscriptions, and no telemetry. You use **your own** API key
from [OpenRouter](https://openrouter.ai/keys) (free credits on sign-up),
OpenAI, or a local [Ollama](https://ollama.com) instance. Everything —
characters, settings, translation history — lives in a local SQLite
database beside the executable. Nobody sees your data but you.

## Features

- **Character Management** — create characters with name, description, and
  voice examples (before/after pairs that teach the LLM your character's
  speech style). Auto-generate voice examples from a personality prompt.
- **LLM Translation** — highlight your typed message and get an in-character
  rewrite in one click. Supports emote mode (`/em` / `/me` narration).
- **Quick Phrases** — 8 customizable quick-phrase buttons per character for
  greetings, farewells, or any lines you use often.
- **Translation History** — last 50 translations saved locally, double-click
  any entry to copy it back to the clipboard.
- **Global Hotkey** — summons the RP Translator window from anywhere
  (configurable; default `Ctrl+Shift+T`).
- **Always-on-Top** — keep the translator floating above WoW so you never
  Alt-Tab.
- **Multi-Provider LLM** — connects to OpenRouter, OpenAI, Ollama, or any
  OpenAI-compatible custom endpoint. A preset dropdown handles the common
  providers; flip to "Custom" for your own.
- **Clipboard Integration** — translations are automatically copied to the
  clipboard on completion.
- **System Tray** — runs minimized with single-instance locking so you never
  spawn a second copy.
- **Portable Mode** — drop a `.portable` file next to the binary and the
  database lives beside the executable instead of `%APPDATA%`.
- **Dark Fantasy Theme** — warm gold-on-dark palette built for the WoW
  aesthetic.

## Quick Start

1. **Install WebView2** — the [Evergreen
   installer](https://developer.microsoft.com/microsoft-edge/webview2/) is
   all you need. Windows 11 ships it by default.
2. **Get an API key** — create one at
   [OpenRouter](https://openrouter.ai/keys) (free credits on sign-up), or
   point RP Companion at your own Ollama/OpenAI endpoint.
3. **Download & launch** — grab the latest binary from
   [Releases](https://github.com/RGonzalezTech/rp-companion/releases),
   extract it anywhere, and run `RP Companion.exe`.
4. **Configure** — paste your API key into Settings, select your LLM
   provider, and create your first character.
5. **Use it** — type a message in WoW's chat box, press `Ctrl+Shift+T` to
   summon the translator, paste your line, and hit Translate.

## Windows SmartScreen Notice

Because the portable `.exe` is unsigned, Windows Defender SmartScreen may
show a warning on first launch. Click **More info** → **Run anyway** to
proceed. The full source code is open for inspection — verify it yourself
or [build from source](docs/INSTALL.md#building-from-source).

## Documentation

- **[docs/INSTALL.md](docs/INSTALL.md)** — installation guide (portable & installed)
- **[GETTING_STARTED.md](GETTING_STARTED.md)** — first-time setup walkthrough
- **[docs/USER_GUIDE.md](docs/USER_GUIDE.md)** — every feature end-to-end
- **[docs/CONFIG.md](docs/CONFIG.md)** — configuration reference
- **[docs/TROUBLESHOOTING.md](docs/TROUBLESHOOTING.md)** — common issues and fixes
- **[docs/DEVELOPER.md](docs/DEVELOPER.md)** — development setup and contributing

## Architecture

```
frontend/src/features/*  →  frontend/bindings/*  (generated, type-safe)
                                  │
                                  ▼
                         internal/bridge/*  (Wails v3 services + DTOs)
                                  │
                    ┌─────────────┴─────────────┐
                    ▼                           ▼
           internal/core/*              internal/platform/*
          (pure Go, zero Wails)         (OS adapters + stubs)
```

Three strict layers with no import crossing. **Core** holds all business
logic (LLM translation, character management, Quick Phrase CRUD) in pure Go
with zero Wails imports. **Bridge** exposes core services to the frontend
through generated TypeScript bindings. **Platform** owns OS integration —
clipboard, global hotkey, tray, window flags, and crash recovery — gated
behind build tags so Linux stubs never break.

## For AI Agents

Read [`AGENTS.md`](AGENTS.md) — it defines the 3-layer contract,
write-ownership rules, and the `wails3 task verify` gate that must pass
before any PR merges.
