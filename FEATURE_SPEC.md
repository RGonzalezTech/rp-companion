# RP Companion — Feature Specification

> **App name:** RP Companion. **Window title:** RP Translator.

A desktop tool that rewrites short chat messages into your WoW roleplaying character's voice, using an LLM. You pick your character, type what you want to say, and get a stylized version on your clipboard ready to paste into the game.

---

## Core Workflow

1. User types a short message (e.g. "gj team")
2. The app sends it to an LLM API with a system prompt that describes the selected character's voice
3. The LLM rewrites the message in that voice (e.g. "The Light protects us!")
4. The result is copied to clipboard automatically and saved to history

---

## 1. Character Management

Each character has:
- **Name** (required)
- **Race** (required)
- **Class** (required)
- **Backstory** (optional free-text)
- **Notes** (optional free-text)
- **Voice examples** — a list of before/after pairs showing how the character talks

Character CRUD via dropdown selector. Delete asks for confirmation.

### Voice Examples

The single most important lever for output quality. Each example is a `before → after` pair:

```
gj team       → The Light smiles upon us!
incoming      → Steel yourselves, they come!
help %t       → Elune guide you, %t.
```

The LLM system prompt includes these examples as "You talk like this:" so it matches the character's speech patterns. Users can add/remove examples manually.

### Auto-Generate Voice Examples

A "Generate" button calls the LLM with the character's race, class, and backstory and asks it to produce 3 example before/after pairs (as JSON). The generated examples populate the UI but are not saved until the user clicks Save. Handles LLM responses wrapped in markdown code fences.

---

## 2. Translation

### LLM System Prompt

Built from the character's profile and voice examples. The prompt instructs the LLM:
- The character's identity (name, race, class, backstory, notes)
- Their speech patterns (the voice examples)
- Act as a translator, not a conversation partner — only rewrite wording and style, preserve meaning/facts/intent
- Keep it short, like real WoW chat
- Game codes (%t, %f, %n) pass through unchanged

### Emote Mode

If the user's input starts with `/em`, `/e`, or `/me`, the app enters emote mode:
- The prefix is stripped from the message
- An extra instruction is appended to the system prompt: "Rewrite this as a single line of third-person /em narrative — physical description, not dialogue"
- On successful translation, `/em ` is prepended back to the result
- Error messages should NOT get the `/em` prefix

### LLM API

Calls a chat completions API (OpenAI-compatible). The app sends system + user messages, receives the assistant's response, and extracts the text content. Default model is configurable. 30s timeout.

Error handling:
- Missing API key → start normally; translating points the user to Settings
- HTTP errors → show status code and truncated body
- Timeout → "Translation timed out. Try again."
- Network errors → "Network error. Check your connection."
- Other exceptions → pass through the error message

---

## 3. Quick Phrases

Per-character one-click phrase buttons. Up to 8 per character.

Each quick phrase has:
- **Label** — button text (short, e.g. "hello", "thanks")
- **Phrase** — the full text that gets loaded into the input and translated
- **Sort order** — for arranging buttons

Clicking a button fills the input with the phrase and auto-translates. Right-click opens a context menu with Edit and Delete. The "+" button adds new phrases; disabled when at the 8-phrase cap.

---

## 4. Translation History

Every successful translation is saved with:
- Character ID (nullable — survives character deletion)
- Original text
- Translated text
- Timestamp (auto-generated)

History is shown in a scrollable list (newest first, last 50 entries). Each entry shows: `[HH:MM] CharacterName: original → translated` (truncated at ~80 chars).

Double-clicking a history entry copies the translated text to clipboard. A "Clear History" button deletes all entries with confirmation.

---

## 5. Settings

Persisted as a simple key-value file (JSON). Current settings:

| Setting | Default | Description |
|---|---|---|
| `hotkey` | `Ctrl+Shift+T` | Global hotkey that brings the app window to the foreground |
| `always_on_top` | `false` | Whether the window floats above other apps (for windowed game mode) |

### Hotkey Configuration

A dialog lets the user press any modifier+key combination. Modifiers supported: Ctrl, Shift, Alt. The key must include at least one modifier plus a regular key. The hotkey is registered as a global keyboard hook — it works even when the app is in the background, summoning the window to the foreground and focusing the input.

### Always-on-Top

Toggle in the Settings menu. Updates the window flag immediately.

---

## 6. API Key & Provider Configuration

The app supports any OpenAI-compatible provider: OpenRouter (recommended default), OpenAI, Ollama (local), or a custom endpoint. The API key and provider are configured in the Settings panel — no environment variable required.

Provider presets auto-fill the base URL:
- **OpenRouter:** `https://openrouter.ai/api/v1` (key format: `sk-or-v1-...`)
- **OpenAI:** `https://api.openai.com/v1` (key format: `sk-proj-...`)
- **Ollama:** `http://localhost:11434/v1` (no key required)
- **Custom:** user-specified base URL and key

A "Test Connection" button validates connectivity before saving.

---

## 7. Window & UI Behaviors

- Default size ~520x520, minimum ~440x380
- Window title: "RP Translator"
- Dark fantasy theme (parchment/warm-toned palette)
- **Global hotkey** (configurable) brings window to front and focuses input from anywhere
- **Ctrl+Enter** keyboard shortcut triggers translation
- Translate button disabled until a character is selected AND input has text
- Copy button briefly shows "Copied!" for 1.5s after copying
- Status bar at the bottom shows current hotkey registration status (success or error)

---

## 8. Data Model

### Characters
- id, name, race, class, backstory, notes

### Voice Examples
- id, character_id (FK → characters, cascade delete), before_text, after_text

### Translations (history)
- id, character_id (FK → characters, set null on delete), original_text, translated_text, created_at

### Quick Phrases
- id, character_id (FK → characters, cascade delete), label, phrase, sort_order

---

## 9. Startup & Error Handling

1. Check for API key in config or env var — if missing, log a warning and start anyway
2. Initialize data store (create tables if needed, run pending schema migrations)
3. Register global hotkey
4. Launch main window

On any unhandled exception at startup: show an error dialog with the exception message (especially important for frozen/bundled builds where stderr is invisible).

---

## 10. Non-Goals (things the app does NOT do)

- No in-game UI — it's a separate desktop window
- No multiplayer/collaboration features
- No account system or cloud sync
- Model selection is available in Settings (user can change the model in the UI)
- No batch translation
- No undo for translations
- No export/import of characters
- No speech-to-text or text-to-speech
