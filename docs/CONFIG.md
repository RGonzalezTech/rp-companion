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

## LLM Provider Presets

When you set `llm_provider`, the `llm_base_url` is populated automatically:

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
```
