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
- An **OpenRouter account** (free sign-up), another OpenAI-compatible API
  provider, or [Ollama](https://ollama.com) running on your own machine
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
2. Under the latest version, download `rp-companion.exe`. There's nothing to
   extract.
3. Move it into its own folder, such as `Documents\RP Companion`. The app keeps
   its data next to the `.exe`, so don't run it from Downloads or a temp folder.
4. [Add your API key](#add-your-api-key).
5. Double-click `rp-companion.exe` to launch.

**Making it portable:** The app auto-detects portable mode — if it's not in
`Program Files`, it treats its directory as the data directory. To be explicit,
create an empty file named `.portable` next to the .exe. Everything (config,
database, logs) stays in that folder, making it easy to move to a USB drive or
sync with Dropbox.

**Updating:** Quit the app, download the new `rp-companion.exe`, and replace the
old one. Leave `data.db`, `config.toml`, and `.portable` where they are.

### Option 2: Installed (NSIS)

1. Download `rp-companion-amd64-installer.exe` from the
   [GitHub Releases page](https://github.com/RGonzalezTech/rp-companion/releases)
   and run it.
2. The app installs to `C:\Program Files\RGonzalezTech\RP Companion\`. Keep
   that folder. Anywhere outside `Program Files`, the app keeps its data next to
   the `.exe`, and uninstalling deletes it.
3. [Add your API key](#add-your-api-key).
4. Open RP Companion from the Start Menu or desktop shortcut.

Your data lives in `%APPDATA%\rp-companion\` (that's
`C:\Users\<you>\AppData\Roaming\rp-companion\`).

> **Note:** Installed mode stores config and database separately from the
> executable. If you switch between portable and installed, your characters
> and settings won't carry over unless you copy `data.db` and `config.toml`
> between the two locations.

### Add Your API Key

Do this before your first launch. Without a key, v0.3.0 and older show an
**API Key Required** message and close, so you can't add the key in Settings.

1. Open the data folder: the folder with `rp-companion.exe` if you went
   portable, or `%APPDATA%\rp-companion\` if you used the installer. Create the
   folder if it isn't there.
2. Create a text file there named `config.toml`. Make sure Windows doesn't save
   it as `config.toml.txt`.
3. Paste in the lines for your provider, then save.

OpenRouter (see [Getting an API Key](USER_GUIDE.md#getting-an-api-key)):

```toml
llm_api_key = "your-key-here"
```

OpenAI:

```toml
llm_provider = "openai"
llm_base_url = "https://api.openai.com/v1"
llm_model = "gpt-4o-mini"
llm_api_key = "your-key-here"
```

Ollama doesn't need a real key, but the app needs something in that line. Use a
model you've already downloaded:

```toml
llm_provider = "ollama"
llm_base_url = "http://localhost:11434/v1"
llm_model = "your-model-name"
llm_api_key = "ollama"
```

After the first launch, you can change all of this in Settings (gear icon).

Setting the `OPENROUTER_API_KEY` environment variable works too. It overrides
the key in Settings each time the app starts.

---

## Portable vs Installed — Where Everything Lives

| What | Portable | Installed |
|---|---|---|
| **Executable** | Your chosen folder | `C:\Program Files\RGonzalezTech\RP Companion\` |
| **config.toml** | Same folder as .exe | `%APPDATA%\rp-companion\` |
| **data.db** (characters, history) | Same folder as .exe | `%APPDATA%\rp-companion\` |
| **Logs** | `logs\` next to .exe | `%APPDATA%\rp-companion\logs\` |
| **Crash dumps** | `crashes\` next to .exe | `%APPDATA%\rp-companion\crashes\` |

---

## Building from Source

If you prefer to build the app yourself, or want to contribute:

**Prerequisites:**
- [Go 1.27+](https://go.dev/dl/)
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

The built executable lands in `bin/`. Run it directly or copy the folder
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

**Installed mode:** Use Windows Settings → Apps → RP Companion → Uninstall.
This removes the executable and Start
Menu shortcut but leaves your data in `%APPDATA%\rp-companion\` — delete that
folder manually if you want to remove everything.

---

## Next Steps

- [USER_GUIDE.md](USER_GUIDE.md) — walkthrough of every feature
- [TROUBLESHOOTING.md](TROUBLESHOOTING.md) — common issues and fixes
