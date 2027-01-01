# RP Companion — User Guide

Welcome to RP Companion, the desktop app that translates your short chat messages
into your World of Warcraft character's voice. Pick a character, type what you
want to say, and the app rewrites it — then copies the result straight to your
clipboard so you can paste it into the game. No tabbing out to a browser, no
copy-pasting prompt templates. Just type and go.

---

## Getting an API Key

RP Companion uses an LLM to rewrite your messages, and you need an API key to
talk to that LLM. The app works with any OpenAI-compatible provider — the
default is **OpenRouter**, which gives you access to dozens of models without
managing separate accounts.

**To get started with OpenRouter:**

1. Go to [openrouter.ai](https://openrouter.ai) and sign up (free).
2. Head to the [Keys page](https://openrouter.ai/keys) and create a new API key.
3. Copy the key — it starts with `sk-or-v1-`.

**Alternative providers** (all work out of the box):

| Provider | Signup Link | Notes |
|---|---|---|
| OpenAI | [platform.openai.com](https://platform.openai.com) | Keys start with `sk-` |
| Ollama | Local install from [ollama.com](https://ollama.com) | Free, runs on your own machine |
| Custom | Any OpenAI-compatible endpoint | Use the Custom preset in Settings |

**How to give RP Companion your key:**

- **First launch:** add the key to `config.toml` before you open the app.
  [Copy-paste setup](INSTALL.md#add-your-api-key).
- **Later:** open Settings (gear icon, top-right), paste your key into the API
  Key field, and click Save.
- **Environment variable:** set `OPENROUTER_API_KEY` to your key. On Windows,
  search "Edit environment variables" in the Start menu, add a new user
  variable, and restart the app. It overrides the key in Settings each time the
  app starts.

> Without a key, v0.3.0 and older show an API Key Required dialog on startup
> and close, so you can't add your first key in Settings.

---

## Creating Your First Character

Characters are the heart of the app. Each one represents a WoW persona you
roleplay, and the app uses your character's profile to shape translations.

**To create a character:**

1. Click the **+ New Character** button next to the character dropdown.
2. Fill in **Name** (required), **Race** (required), and **Class** (required).
3. Optionally add a **Backstory** and **Notes** — these get fed into the LLM
   prompt and help the app nail your character's voice.
4. Click **Save**.

You'll see your new character appear in the dropdown at the top of the window.
Select them before translating.

You can edit or delete characters from the same dropdown menu. Deleting a
character asks for confirmation — it also removes their voice examples and
quick phrases, so be sure before you confirm.

---

## Voice Examples

Voice examples are the single most important thing you can do to get great
translations. Each example is a **before → after** pair showing how your
character speaks:

```
Original:     gj team
Translated:   The Light smiles upon us!

Original:     incoming
Translated:   Steel yourselves, they come!
```

The app includes these in the system prompt as "You talk like this," so the
LLM learns your character's speech patterns, vocabulary, and tone. A handful of
good examples goes further than a long backstory paragraph.

**Adding examples manually:** Open your character's edit screen and add pairs
in the Voice Examples section. Use the text from your actual RP sessions — real
chat is better than invented samples.

**Suggesting an "after":** Type the "before" text, then click **Suggest** and
the LLM drafts the "after" in your character's voice, using the profile and
your existing examples. Edit it if needed, then click **Add** to save it —
nothing is saved until you do.

**Auto-generating examples:** Hit the **Generate Examples** button and the LLM will
create 3 example pairs using your character's race, class, backstory, and notes.
The **Before** is written like casual, out-of-character chat you'd actually type
("hey guys whats up"), the **After** is the same message in your character's voice,
and one pair is an `/em` emote. This is a great starting point. The suggestions pop up in the UI but aren't
saved until you review them and click Save — edit or delete any that don't fit.

**Tips for good voice examples:**
- Keep the "before" side short — think real WoW chat length.
- Make the "after" side sound like actual in-character speech.
- Include 3–6 examples for best results.
- Game codes like `%t`, `%f`, and `%n` pass through unchanged, so include them
  if your character uses them.

---

## Translating Messages

This is the main loop:

1. **Select your character** from the dropdown.
2. **Type your message** in the input box — keep it short, like real WoW chat.
3. **Click Translate** or press **Ctrl+Enter**.

The app sends your message to the LLM along with your character's profile and
voice examples. The response appears in the output area and is automatically
**copied to your clipboard** with a "Copied!" toast that fades after 1.5 seconds.

Paste it into WoW with Ctrl+V and you're done.

> The Translate button stays disabled until you've selected a character AND
> typed something in the input. This keeps you from accidentally sending a
> blank or characterless request.

---

## Emote Mode

If your input starts with `/em`, `/e`, or `/me`, the app switches to emote
mode. Instead of rewriting dialogue, it produces a third-person `/em` narrative
— physical description and action, not speech.

```
Input:   /em notices the enemy camp in the distance
Output:  /em narrows her eyes, peering through the mist toward the
         faint glow of campfires ahead.
```

The prefix is stripped before sending, and an extra instruction is added to the
LLM prompt: "Rewrite this as a single line of third-person /em narrative."
`/em ` is prepended back to the result, so what lands on your clipboard is
ready to paste into the WoW chat bar as-is.

> Normal dialogue mode and emote mode use the same Translate button — just
> start your input with one of the prefixes and the app handles the rest.

---

## Quick Phrases

Quick phrases are one-click buttons tied to a character. Each stores a label
and a full phrase — click the button and the phrase fills the input and
auto-translates. Perfect for greetings, farewells, and common battle cries.

- **Up to 8 per character.**
- **Click** a button → phrase loads and translates immediately.
- **Right-click** a button → Edit or Delete from the context menu.
- **The + button** adds a new phrase. It's disabled when you've hit 8.

Quick phrases live with your character — switching characters switches the
button row. They're great for your character's signature lines or phrases you
find yourself typing over and over.

---

## Translation History

Every successful translation is saved to history — up to 50 entries, newest
first. Each entry shows the timestamp, character name, and original →
translated text (truncated to fit).

- **Scroll** through the history panel to review past translations.
- **Double-click** any entry to copy the translated text to your clipboard.
- **Clear History** deletes all entries. It asks for confirmation first.

History survives character deletion — entries from deleted characters still
show up, they just won't have a character name attached.

---

## Settings

Open Settings from the gear icon in the top-right corner. Here's what you can
configure:

### Hotkey
The global hotkey summons the RP Companion window from anywhere — even when
WoW has focus. The default is **Ctrl+Shift+T**. Click the hotkey field and
press a new combination to change it. Supported modifiers: Ctrl, Shift, Alt.
The status bar at the bottom of the window shows whether the hotkey registered
successfully.

### Always-on-Top
Keep the RP Companion window floating above other windows. Handy when you're
running WoW in windowed mode and want the app always visible.

You can toggle it with the 📌 button in the main window's title bar, or with the
checkbox here. Either way it takes effect immediately (no restart needed) and
is remembered for next time.

### Overlay Mode
Overlay mode turns RP Companion into a HUD that sits over WoW instead of a
separate window. Turn it on with the **Overlay mode** checkbox in Settings. It
applies right away, no restart needed.

The overlay has two states:

- **Passive** — the window is faded (about 43% visible), floats above WoW,
  and never grabs focus. Your mouse clicks pass straight through it to the
  game, so it won't get in your way.
- **Interactive** — press your hotkey (or use **Show** in the tray menu). The
  window turns fully opaque, takes focus, and whatever you type goes into the
  chat intent box. Translating keeps it interactive, and the result is still
  copied to your clipboard automatically. Pressing the hotkey again just
  re-focuses it.

To go back to passive:

- Press **Esc**. Focus returns to the window you were in when you pressed the
  **hotkey** (WoW), so you can paste right away. Tray → **Show** only makes
  the overlay interactive; it doesn't remember a window to go back to, so
  after it Esc just fades the overlay.
- Or just click into WoW (or Alt-Tab to it). It fades back without pulling
  focus anywhere else.

Opening RP Companion's own Settings or Character windows won't make the
overlay go passive.

**Moving it:** while the overlay is interactive, drag it by any empty area of
the window (not buttons or fields). The position is remembered, even across
restarts.

While overlay mode is on, the window has no frame, doesn't show in the taskbar,
and the 📌 pin button is hidden (the overlay is always on top). Turn overlay
mode off and your previous pinned or unpinned choice comes back. To close the
app, click the ✕ in the title bar; if the overlay is faded, press the hotkey
first so it takes clicks. The tray icon's **Quit** works too.

**Requirement:** overlay mode only works when WoW runs in **Windowed** or
**Windowed (Fullscreen)** mode. Windows can't draw over a game in exclusive
fullscreen. Set it in WoW under System → Graphics → Display Mode. Overlay mode
is Windows only.

### LLM Provider
The preset dropdown auto-fills the base URL for common providers:

- **OpenRouter** (default) — `https://openrouter.ai/api/v1`
- **OpenAI** — `https://api.openai.com/v1`
- **Ollama** — `http://localhost:11434/v1`
- **Custom** — your own endpoint

Changing the preset overwrites the base URL. You can also type a URL directly
into the Base URL field if your provider isn't listed.

### Model
The model name sent to the API. Default is `openai/gpt-4o-mini`. Change this if
you prefer a different model — any model your provider supports is fair game.

### Temperature
A slider from 0.0 to 2.0 (default 0.7). Lower values produce more predictable,
consistent output. Higher values add variety and creativity. If translations
feel too samey, bump it up. If they sound unhinged, dial it down.

### Max Tokens
Limits how long the LLM's response can be. Default is 256, which is plenty for
a single line of WoW chat. Increase this if you're getting cut-off translations.

### API Key
Password-masked field. Paste your key here and it's saved to your config file.
If you also set the `OPENROUTER_API_KEY` environment variable, the env var
takes priority.

---

## Tips & Tricks

**Voice examples are everything.** The app's prompt quality depends almost
entirely on having good before/after pairs. Three solid examples from your
actual RP logs beat a novella-length backstory. Think "this is what my character
would actually type into the chat bar."

**Keep input short.** The app is designed for real WoW chat — one or two
sentences, the kind of thing you'd type while running between pulls. Long
paragraphs won't translate any better and take longer to process.

**Game codes pass through.** `%t` (target), `%f` (focus), and `%n` (name)
appear verbatim in both your input and the translation. The LLM sees them as
placeholders and leaves them alone.

**Use quick phrases for your greatest hits.** Greetings, farewells, battle
cries, class-specific lines — anything you type more than a few times deserves
a quick phrase button. It's faster than retyping and you get the same LLM
polish every time.

**Emote mode works for `/e` and `/me` too.** The same third-person narrative
instruction applies regardless of which prefix you use. `/me sighs` and
`/e sighs` produce the same style of output.

**The app is a companion, not a chatbot.** It translates what you write — it
doesn't generate original content for you. You control what gets said; the LLM
just says it in character.

**Match the model to your budget.** `openai/gpt-4o-mini` is cheap and fast.
If you want richer results, try `anthropic/claude-3-haiku` or
`openai/gpt-4o`. OpenRouter lets you switch models without changing your API
key — just update the model field in Settings.

---

## Need Help?

Check out the other docs in this folder:

- **[INSTALL.md](INSTALL.md)** — installation, system requirements, building from source
- **[TROUBLESHOOTING.md](TROUBLESHOOTING.md)** — common problems and fixes
