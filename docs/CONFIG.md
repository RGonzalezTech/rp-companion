# Configuration

RP Companion uses a TOML configuration file (`config.toml`). On first run,
defaults are used if no config file exists.

## Config File Location

| Mode | Path |
|------|------|
| Portable | Next to `rp-companion.exe` (when `.portable` file exists or exe is outside Program Files) |
| Installed | `%APPDATA%\rp-companion\config.toml` |

Portable mode is auto-detected: if a `.portable` file lives next to the
executable, or the executable is not in `Program Files`, all data (config,
database, logs) lives alongside the exe.

## Schema

### General Settings

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `api_base_url` | string | `""` | Reserved for future API endpoint. Currently unused. |
| `auto_start` | bool | `false` | Launch RP Companion when Windows starts. |
| `log_level` | string | `"info"` | Log verbosity: `"debug"`, `"info"`, `"warn"`, or `"error"`. |

### LLM Settings

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `llm_provider` | string | `"openrouter"` | Provider preset: `"openrouter"`, `"openai"`, `"ollama"`, or `"custom"`. |
| `llm_base_url` | string | `"https://openrouter.ai/api/v1"` | OpenAI-compatible API base URL. Set automatically by provider preset. |
| `llm_api_key` | string | `""` | API key for the LLM provider. |
| `llm_model` | string | `"openai/gpt-4o-mini"` | Model identifier (provider-specific format). |
| `llm_temperature` | float | `0.7` | Sampling temperature (0.0–2.0). Higher = more creative. |
| `llm_max_tokens` | int | `256` | Maximum tokens in the response. |

### UI Settings

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `hotkey` | string | `"Ctrl+Shift+T"` | Global hotkey to summon the app window. |
| `always_on_top` | bool | `false` | Keep window above other apps (useful for windowed game mode). Also toggled live by the 📌 title-bar button and the Settings checkbox. |
| `overlay_mode` | bool | `false` | Overlay mode: the window floats faded and click-through over WoW until you summon it. Windows only; other builds just store the value. Applies immediately. See the [User Guide](USER_GUIDE.md#overlay-mode). |
| `overlay_x` | int | `0` | Overlay window X position, in physical pixels. Written by the app; you don't need to edit it. |
| `overlay_y` | int | `0` | Overlay window Y position, in physical pixels. Written by the app. |
| `overlay_w` | int | `0` | Overlay window width, in physical pixels. Written by the app. |
| `overlay_h` | int | `0` | Overlay window height, in physical pixels. Written by the app. |
| `overlay_has_bounds` | bool | `false` | Set by the app once a position has been saved. When `false`, the window uses its normal size and position. |

The `overlay_x/y/w/h` values are saved when the overlay goes back to passive
(Esc or clicking away) and when overlay mode is turned off. They are not
saved if the app quits while the overlay is interactive, so a move made just
before quitting is lost. When overlay mode is enabled they are restored and
clamped to the nearest monitor's work area, so a saved spot on an unplugged
monitor can't leave the window off-screen.

## LLM Provider Presets

Picking a provider in Settings fills in the base URL for you. If you edit the
file by hand, set both `llm_provider` and `llm_base_url`:

| Provider | Base URL |
|----------|----------|
| `openrouter` | `https://openrouter.ai/api/v1` |
| `openai` | `https://api.openai.com/v1` |
| `ollama` | `http://localhost:11434/v1` |
| `custom` | User-provided (set `llm_base_url` manually) |

## Hotkey Format

Hotkeys use the format `Modifier+Modifier+Key`:

- Modifiers: `Ctrl`, `Shift`, `Alt` (at least one required)
- Key: any single character or named key

Valid examples:
- `Ctrl+Shift+T` (default)
- `Ctrl+Alt+R`
- `Ctrl+Shift+Space`

## Example config.toml

```toml
# General
api_base_url = ""
auto_start = false
log_level = "info"

# LLM
llm_provider = "openrouter"
llm_base_url = "https://openrouter.ai/api/v1"
llm_api_key = "sk-or-v1-..."
llm_model = "openai/gpt-4o-mini"
llm_temperature = 0.7
llm_max_tokens = 256

# UI
hotkey = "Ctrl+Shift+T"
always_on_top = false
overlay_mode = false

# Overlay position (written by the app, physical pixels)
overlay_x = 0
overlay_y = 0
overlay_w = 0
overlay_h = 0
overlay_has_bounds = false
```
