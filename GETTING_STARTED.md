# Getting Started — RP Companion

RP Companion is a desktop app for WoW roleplayers. It takes a short chat
message, runs it through an LLM with your character's voice, and copies the
result to your clipboard. This guide gets you from zero to translating in
under 10 minutes.

> **Platform:** Windows-only for now — I play on Windows. Linux/macOS
> builds exist but are missing OS integration hooks. If you're on another
> platform, chime in on the [Linux](https://github.com/RGonzalezTech/rp-companion/issues/26)
> or [macOS](https://github.com/RGonzalezTech/rp-companion/issues/25) issue.

## Prerequisites

- **WebView2 runtime** — required for the UI. Windows 11 ships it
  automatically. On Windows 10, run the [Evergreen
  installer](https://developer.microsoft.com/microsoft-edge/webview2/) once.
- **LLM API key** — RP Companion talks to any OpenAI-compatible endpoint.
  The easiest path is [OpenRouter](https://openrouter.ai/keys) (free credits
  on sign-up). Also supported: OpenAI, Ollama (local), or any custom
  endpoint.

You do **not** need Go, Node, or Wails installed as a user — only the
released `.exe` and the two items above.

## Installation

### Option A: Download a prebuilt binary (recommended)

1. Go to
   [Releases](https://github.com/RGonzalezTech/rp-companion/releases).
2. Download `rp-companion-amd64-installer.exe` (installer) or
   `rp-companion.exe` (portable, no install).
3. Run the installer, or move `rp-companion.exe` into its own folder.

### Option B: Build from source

```bash
# Prerequisites: Go 1.27+, Node 20+, Wails v3 CLI
git clone https://github.com/RGonzalezTech/rp-companion
cd rp-companion
go mod download
cd frontend && npm install && cd ..
wails3 build
# Binary lands in bin/
```

## First Launch

1. **API Key** — add your key to `config.toml` *before* you launch. v0.3.0
   and older close on startup without one.
   [Copy-paste setup for OpenRouter, OpenAI, and Ollama](docs/INSTALL.md#add-your-api-key).
2. **Launch** — open the app. You can switch providers later in Settings (gear
   icon), or pick "Custom" and enter any OpenAI-compatible base URL.
3. **Create a Character** — pick **+ New Character…** in the character dropdown.
   Give them a name, race, and class, and at least one voice example (a
   `before → after` pair showing how they talk). More examples produce
   better translations. You can also have the LLM generate examples for you.
4. **Done** — you're ready to translate.

## How to Use

1. Type a chat message in WoW (or anywhere).
2. Press `Ctrl+Shift+T` (or your configured hotkey) to summon RP Companion.
3. Paste your line into the input box and click **Translate** (or press
   Enter).
4. The translation is automatically copied to your clipboard.
5. Paste it back into WoW.

That's the core loop. It's designed to be fast: summon, paste, translate,
paste back — no mouse needed after step 4 if you're using the hotkey.

## Quick Phrases

Each character has 8 Quick Phrase buttons. These are pre-translated lines
you use often (greetings, threats, farewells). Set them up in the Quick
Phrases tab of any character:

1. Click a phrase slot to open the editor.
2. Type the original text and the translated version.
3. In the main window, click the phrase button to auto-fill and copy it.

## Settings Overview

- **LLM Provider** — presets for OpenRouter, OpenAI, and Ollama, plus a
  Custom field for any OpenAI-compatible endpoint.
- **API Key** — stored locally in your config file, never sent anywhere
  except your chosen LLM endpoint.
- **Model** — free-text field so you can pin a specific model (e.g.
  `anthropic/claude-3.5-sonnet`).
- **Hotkey** — the keyboard shortcut that summons the window. Default is
  `Ctrl+Shift+T`. Change it to any modifier + key combination.
- **Always-on-Top** — keeps RP Companion floating above other windows,
  including WoW.
- **Emote Mode** — when enabled, wraps translations with `/em ` so they
  appear as `/me` narration in WoW.
- **System Tray** — minimizes to the tray instead of the taskbar. Right-click
  the tray icon to show the window or quit. Toggle always-on-top with the 📌
  button in the title bar or the checkbox in Settings.

## Common Pitfalls

### WebView2 not found

Windows 11 ships WebView2; Windows 10 may not. Error message: "WebView2
runtime not found." Fix: download and run the [Evergreen
installer](https://developer.microsoft.com/microsoft-edge/webview2/).

### API key errors

- **"Invalid API key"** — check that the key is pasted correctly into
  Settings (no trailing spaces) and that the provider dropdown matches where
  the key came from. An OpenRouter key won't work with the OpenAI preset.
- **"401 Unauthorized"** — your key may be expired or revoked. Generate a
  fresh one at your provider's dashboard.
- **"Connection refused"** — if using Ollama locally, make sure
  `ollama serve` is running and the base URL is correct (default
  `http://localhost:11434/v1`).

### Portable mode

If `rp-companion.exe` is anywhere outside `Program Files`, the database and
config are stored beside it. To force this inside `Program Files`, create an
empty file named `.portable` next to `rp-companion.exe`.

### Config file location

- **Installed mode:** `%APPDATA%\rp-companion\config.toml`
- **Portable mode:** same directory as the `.exe`
