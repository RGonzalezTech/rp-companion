# RP Companion — Troubleshooting

## WebView2 Not Found

**Symptom:** The app opens but shows no window, only a tray icon, or you see
"WebView2 runtime not found" in the logs.

**Cause:** RP Companion uses Microsoft Edge WebView2 for its UI. Windows 11
ships it by default, but Windows 10 may not have it installed.

**Fix:** Download and install the **Evergreen WebView2 Runtime** from
[Microsoft's download page](https://developer.microsoft.com/microsoft-edge/webview2/).
Choose the "Evergreen Standalone Installer" for your architecture (x64). After
installation, restart the app. No reboot needed.

> If you're on Windows 10 N or KN editions, you may also need the
> [Media Feature Pack](https://support.microsoft.com/en-us/topic/media-feature-pack-for-windows-10-n-and-windows-10-kn-editions).

---

## API Key Errors (401 Unauthorized)

**Symptom:** Translations fail with "401 Unauthorized" or "Invalid API key."

**Checklist:**

1. **Key format:** OpenRouter keys start with `sk-or-v1-`. OpenAI keys start
   with `sk-`. Make sure you copied the full key without extra spaces.
2. **Credits/balance:** On OpenRouter, go to [Settings → Credits](https://openrouter.ai/settings)
   and check that you have a positive balance. Free credits may have expired.
3. **Wrong provider:** If you switched to OpenAI, make sure you changed the
   base URL in Settings — the default base URL points to OpenRouter, and
   OpenRouter won't accept an OpenAI key.
4. **Env var vs config:** If you set both `OPENROUTER_API_KEY` and the config
   API key, the env var wins. Check that the env var has the right value.

---

## Translation Timed Out

**Symptom:** "Translation timed out. Try again."

**Cause:** The LLM didn't respond within 30 seconds.

**Fixes:**
- Check your internet connection.
- Try again — occasional network hiccups are normal.
- If you're using Ollama locally, make sure the Ollama server is running
  (`ollama serve`) and the model is downloaded (`ollama pull <model>`).
- Large models can be slow on free OpenRouter tiers. Try switching to a faster
  model like `openai/gpt-4o-mini` in Settings.

---

## Hotkey Not Working

**Symptom:** Pressing the hotkey doesn't bring the window to the front.

**Fixes:**
- Check the status bar at the bottom of the app — it shows "Hotkey: Ctrl+Shift+T
  registered" in green if it's working, or an error message in red.
- Another app may have claimed the same hotkey. Discord, GeForce Experience,
  screenshot tools, and some keyboard software are common culprits. Try a
  different combination in Settings.
- Open Settings and click the hotkey field to record a new combination. Stick
  to Ctrl+Shift+<key> for best compatibility — plain Alt+<key> combos conflict
  with menu accelerators in many apps.

**Hotkey shows error in status bar:**
The status bar will display a friendly message if registration failed — usually
a note to try a different combination in Settings. This happens when another
app already grabbed that shortcut.

---

## Overlay Mode

### Overlay doesn't show over WoW

WoW is probably in exclusive fullscreen, which nothing can draw over. In WoW,
go to System → Graphics → Display Mode and choose **Windowed** or **Windowed
(Fullscreen)**. Overlay mode only works in those modes.

### Overlay misbehaves under a tiling window manager

Tools like GlazeWM may tile or un-top normal windows. Overlay mode switches
RP Companion to a tool window and re-asserts top-most, which fixes most
cases. If problems remain, add an ignore rule for `rp-companion.exe` in your
window manager's config.

### Manual checklist (Windows)

Run through this on a real Windows machine with WoW in windowed or borderless
mode after changes to overlay mode. Automated tests only cover the setting
itself.

- [ ] Hotkey from WoW → type → translate a few times → Esc → focus is back in
      WoW → paste works.
- [ ] Clicking into WoW while interactive makes the overlay passive. Alt-Tab to
      WoW does the same.
- [ ] Clicks pass through the overlay to WoW while it is passive.
- [ ] Dragging the overlay while interactive works, and the position is
      remembered after a restart.
- [ ] Two monitors with mixed DPI: the overlay stays faded after moving
      between them, and its size and position are right after the move and
      after a restart.
- [ ] Unplug the monitor the overlay was on: it comes back on a remaining
      monitor.
- [ ] Close WoW while the overlay is interactive: Esc → the overlay goes
      passive, no error, and nothing else takes focus.
- [ ] Spam the hotkey: no hang, and Esc still returns to WoW.
- [ ] Open Settings while interactive: the overlay doesn't drop to passive.
- [ ] Interactive → click Settings → click WoW: the overlay goes passive.
- [ ] With the pin off, open Settings (gear) or a Character window from the
      interactive overlay: it opens above the overlay, and stays above it
      after the overlay goes passive.
- [ ] Enable overlay mode from Settings: Settings stays on top of the overlay
      and keyboard focus stays in Settings.
- [ ] Turning overlay mode on or off doesn't steal focus from the window
      you're in.
- [ ] Toggle **Settings → Always on Top** while overlay is on (the 📌 is
      hidden in overlay mode): the overlay keeps working. Turn overlay off:
      your pin state is left as you had it.
- [ ] Restart with `overlay_mode = true` in `config.toml`: the app starts
      passive.
- [ ] The ✕ in the overlay title bar quits the app (passive: hotkey first so
      it's clickable).
- [ ] Tray → Show while overlay is on: the overlay becomes interactive.
- [ ] The taskbar button and Alt-Tab entry hide and come back when overlay is
      toggled, with no flash.
- [ ] Under GlazeWM: the overlay stays on top after activation.

---

## Clipboard Not Copying

**Symptom:** Translations complete but don't appear on your clipboard, or the
"Copied!" toast doesn't show.

**Fixes:**
- Some clipboard managers (Ditto, Windows Clipboard History, display fusion)
  can lock the clipboard. Try pausing or exiting those tools.
- If you're running RP Companion as administrator, the clipboard may not share
  with non-admin apps (including WoW). Run both at the same privilege level.
- Try copying something manually (Ctrl+C in another app) to confirm clipboard
  works at all. If it doesn't, a system restart usually clears the lock.

---

## Empty Character Dropdown

**Symptom:** The character dropdown is empty, and characters you created are gone.

**Fixes:**
- The database may be looking in the wrong location. Check whether you're in
  portable vs installed mode:
  - **Portable mode:** Database is in the same folder as the .exe (`data.db`).
  - **Installed mode:** Database is in `%APPDATA%\rp-companion\data.db`.
- If you moved the .exe between folders, the database didn't move with it.
  Copy `data.db` from the old location to the new one.
- If the database file is corrupted, delete or rename `data.db` and restart.
  The app will create a fresh database. Your characters will be lost, but the
  app will work again.

---

## Database Migration Failed

**Symptom:** The app fails to start or shows "migrate: ..." in the logs.

**Cause:** A database migration could not be applied. This can happen if the `schema_migrations` table is corrupted or if a migration file contains invalid SQL.

**Fix:** Delete or rename `data.db` and restart the app. The migration engine will create a fresh database with all schema migrations applied. Your characters and history will be lost, but the app will work again. Check the app logs (in the data directory) for the specific migration error before deleting the database.

---

## App Won't Start

**Symptom:** Nothing happens when you double-click the .exe, or it flashes and
closes immediately.

**Checklist:**

1. **WebView2 is installed** — see the WebView2 section above.
2. **API key dialog:** v0.3.0 and older show a dialog and exit if no API key is
   configured. [Add your API key](INSTALL.md#add-your-api-key), then restart.
3. **Crash logs:** Check `logs/` or `crashes/` in the data directory (same
   folder as .exe in portable mode, or `%APPDATA%\rp-companion\` in installed
   mode). Look for any `.log` or `.dmp` files for clues.
4. **Corrupted config:** Rename or delete `config.toml` (in the data directory),
   [add your API key again](INSTALL.md#add-your-api-key), and restart.
5. **Antivirus:** Some antivirus software flags unsigned .exe files. Check your
   quarantine and add an exception if needed.

---

## Network Error

**Symptom:** "Network error. Check your connection."

**Fixes:**
- Verify your internet connection (open a browser, check google.com).
- If you're behind a firewall or corporate proxy, it may be blocking outbound
  HTTPS to the LLM API. OpenRouter and OpenAI both use standard port 443.
- Windows Firewall may have blocked the app. Search "Windows Defender Firewall"
  → "Allow an app through firewall" and add RP Companion.
- For Ollama users: make sure the Ollama server is running. The default base
  URL is `http://localhost:11434/v1` — if Ollama isn't listening on that port,
  translations will fail.

---

## Settings Not Saving

**Symptom:** Changes you make in Settings revert after restart.

**Fixes:**
- Settings save to `config.toml`. Check the file location:
  - **Portable mode:** Same folder as the .exe.
  - **Installed mode:** `%APPDATA%\rp-companion\config.toml`.
- Make sure the file isn't read-only (right-click → Properties → uncheck
  "Read-only").
- If you moved the .exe and a `.portable` file exists in the old location, the
  app may be reading config from the wrong place. Delete the old `.portable`
  file if you no longer need it.
- If settings keep resetting, `config.toml` may be corrupted. Delete it, then
  [add your API key again](INSTALL.md#add-your-api-key) before you restart.

---

## Translation Quality Is Poor

**Symptom:** Translations don't sound like your character, or they're generic
and repetitive.

**Things to try:**

1. **Add more voice examples.** Three to six before/after pairs from your
   actual RP chat produce far better results than a long backstory.
2. **Make examples specific.** "gj team → Well fought, friends!" teaches more
   than "hello → greetings." Use phrases you actually type.
3. **Adjust temperature.** If output feels samey, raise it (0.9–1.2). If it's
   too random or unhinged, lower it (0.3–0.5).
4. **Switch models.** The default `openai/gpt-4o-mini` is fast but not the most
   creative. Try `anthropic/claude-3-haiku` or `google/gemini-flash` for
   different stylistic results.
5. **Keep your backstory focused.** The LLM reads your entire profile every
   time. A tight paragraph about how your character speaks and acts is better
   than pages of lore.

---

## Still Stuck?

If none of these help, check the [USER_GUIDE.md](USER_GUIDE.md) for feature
details, or file an issue on the GitHub repository with your log files attached.
