# RP Companion — Installation Guide

## Platform Support

**Windows is the only supported platform.** I only play on Windows, so
Linux and macOS builds exist but native hotkeys, clipboard, and tray are
stubs — they won't feel like a real app. If you need it, react/comment on
the [Linux](https://github.com/RGonzalezTech/rp-companion/issues/26) or
[macOS](https://github.com/RGonzalezTech/rp-companion/issues/25) issue.
PRs that fill in the stubs are absolutely welcome — I just can't test 'em.

## System Requirements

- **Windows 10 or Windows 11** (64-bit)
- **Microsoft Edge WebView2 Runtime** — included with Windows 11; Windows 10
  users may need to install it separately (see below)
- An **OpenRouter account** (free) or another OpenAI-compatible API provider
- **~50 MB** of free disk space

---

## Installing WebView2

RP Companion's interface runs on WebView2, Microsoft's embedded browser
component. Windows 11 ships it out of the box. On Windows 10, you may need to
install it manually:

1. Download the **Evergreen Standalone Installer** from
   [Microsoft's WebView2 page](https://developer.microsoft.com/microsoft-edge/webview2/).
2. Choose the **x64** version for most systems.
3. Run the installer — it takes about 30 seconds and doesn't require a reboot.

> To check if WebView2 is already installed, open PowerShell and run:
> `Get-ItemProperty "HKLM:\SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"`.
> If you see a `pv` value, you're good.

---

## Download & Install

### Option 1: Portable (Recommended)

The simplest way to run RP Companion — everything lives in one folder.

1. Go to the [GitHub Releases page](https://github.com/RGonzalezTech/rp-companion/releases).
2. Download the latest `rp-companion-windows-amd64.zip`.
3. **Extract the zip** to any folder — your Documents, Desktop, or a dedicated
   Apps folder all work fine. Do not extract to a temp folder.
4. Double-click `rp-companion.exe` to launch.

**What happens on first launch:**
- The app creates `data.db` (your SQLite database) and `config.toml` (your
  settings) in the same folder.
- You'll see an **API Key Required** dialog. Close it, then set up your key:
  - Set the `OPENROUTER_API_KEY` environment variable (see [Getting an API Key](USER_GUIDE.md#getting-an-api-key)),
    then restart, or
  - Launch the app, open Settings (gear icon), paste your key, save, and restart.
- Once the key is configured, the main window opens and you're ready to create
  your first character.

**Making it portable:** The app auto-detects portable mode — if it's not in
`Program Files`, it treats its directory as the data directory. To be explicit,
create an empty file named `.portable` next to the .exe. Everything (config,
database, logs) stays in that folder, making it easy to move to a USB drive or
sync with Dropbox.

**Updating:** Download the new zip, extract it to the same folder, and overwrite
the old files. Your `data.db`, `config.toml`, and `.portable` file are safe —
they're not included in the zip.

### Option 2: Installed (NSIS)

If an NSIS installer is available on the Releases page (`.exe` installer):

1. Download and run the installer.
2. The app installs to `C:\Program Files\RP Companion\`.
3. Your data lives in `%APPDATA%\RP Companion\` (that's
   `C:\Users\<you>\AppData\Roaming\RP Companion\`).
4. A Start Menu shortcut is created automatically.

> **Note:** Installed mode stores config and database separately from the
> executable. If you switch between portable and installed, your characters
> and settings won't carry over unless you copy `data.db` and `config.toml`
> between the two locations.

---

## Portable vs Installed — Where Everything Lives

| What | Portable | Installed |
|---|---|---|
| **Executable** | Your chosen folder | `C:\Program Files\RP Companion\` |
| **config.toml** | Same folder as .exe | `%APPDATA%\RP Companion\` |
| **data.db** (characters, history) | Same folder as .exe | `%APPDATA%\RP Companion\` |
| **Logs** | `logs\` next to .exe | `%APPDATA%\RP Companion\logs\` |
| **Crash dumps** | `crashes\` next to .exe | `%APPDATA%\RP Companion\crashes\` |

---

## Building from Source

If you prefer to build the app yourself, or want to contribute:

**Prerequisites:**
- [Go 1.26+](https://go.dev/dl/)
- [Node.js 20+](https://nodejs.org/) (npm included)
- [Wails v3 CLI](https://wails.io/docs/gettingstarted/installation/)

**Install Wails v3:**
```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

**Clone and build:**
```bash
git clone https://github.com/RGonzalezTech/rp-companion.git
cd rp-companion
go mod download
cd frontend && npm install && cd ..
wails3 build
```

The built executable lands in `build/bin/`. Run it directly or copy the folder
for portable deployment.

**Running the verification suite:**
```bash
wails3 task verify
```

This runs Go tests, frontend tests, binding drift checks, and vulnerability
scanning. All must pass with exit code 0 for a successful build.

---

## Uninstalling

**Portable mode:** Delete the folder. That's it.

**Installed mode:** Use Windows Settings → Apps → RP Companion → Uninstall, or
run the uninstaller from the Start Menu. This removes the executable and Start
Menu shortcut but leaves your data in `%APPDATA%\RP Companion\` — delete that
folder manually if you want to remove everything.

---

## Next Steps

- [USER_GUIDE.md](USER_GUIDE.md) — walkthrough of every feature
- [TROUBLESHOOTING.md](TROUBLESHOOTING.md) — common issues and fixes
