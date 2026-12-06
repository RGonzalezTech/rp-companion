# gui-template

[![CI](https://github.com/RGonzalezTech/gui-template/actions/workflows/ci.yml/badge.svg)](https://github.com/RGonzalezTech/gui-template/actions/workflows/ci.yml)
[![Go Coverage](https://img.shields.io/badge/coverage-80%25-brightgreen)]()
[![Go 1.26+](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go)](https://go.dev)
[![Node 20+](https://img.shields.io/badge/Node-20+-339933?logo=nodedotjs)](https://nodejs.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Modern Wails v3 desktop app skeleton — Go backend + React TypeScript UI +
system tray. For building complex companion apps where the UI matters as
much as the backend.

**Memory:** ~10 MB Go process + WebView2 runtime (~120 MB with window open,
~5 MB tray-only background). Owns the tradeoff.

**For a quick start, read [GETTING_STARTED.md](GETTING_STARTED.md).**

## Quick Start

```bash
# Prerequisites: Go 1.26+, Node 20+, Wails v3 CLI, govulncheck
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
go install golang.org/x/vuln/cmd/govulncheck@latest

# Clone and bootstrap
git clone https://github.com/RGonzalezTech/gui-template my-app && cd my-app
./bootstrap.sh my-app github.com/me/my-app

# Run verification gate
wails3 task verify

# Run in dev mode (hot reload)
wails3 dev
```

## For AI Agents

Read `AGENTS.md` — it's the executable runbook for this codebase. It defines the 3-layer architecture, write-ownership rules, and deterministic verification gate.

## Architecture

```
frontend/src/features/*  -->  frontend/bindings/*  (generated)
                                    |
                                    v
                           internal/bridge/*  (Wails v3 services + DTOs)
                                    |
                      ┌─────────────┴─────────────┐
                      v                           v
             internal/core/*              internal/platform/*
            (pure Go, 0 Wails)           (OS adapters + stubs)
```

## Generated Bindings Layout

Running `wails3 generate bindings -ts -i -clean` creates TypeScript interfaces under `frontend/bindings/`. You will see a deep directory tree starting with `frontend/bindings/github.com/wailsapp/wails/v3/internal/` — this is the fully-qualified Go module path mirrored onto the filesystem. It is NOT a vendored copy of Wails source code. The CLI uses this structure so that generated `.d.ts` files are importable by their canonical Go import path, preventing naming collisions between different modules' exported types. Never hand-edit anything inside `frontend/bindings/`; the `-clean` flag deletes every file not produced by the current generation run, so any manual changes are lost on the next generation.

## Using as a Template

This repo is designed to be forked as a GitHub template. After cloning, run the one-command bootstrap:

```bash
./bootstrap.sh my-app github.com/me/my-app
```

This replaces all placeholder values (`changeme`, `gui-template`), regenerates TypeScript bindings, and runs the full verification gate. See `AGENTS.md` for the AI agent workflow.
