# AGENTS.md — Subagent Operating Manual

> **RP Companion** is a Wails v3 (Go + TypeScript) desktop app for WoW
> roleplayers that translates chat messages into character voice using an LLM.
> For human contributors, read [docs/DEVELOPER.md](docs/DEVELOPER.md) for dev
> setup and [docs/agents/ARCHITECTURE.md](docs/agents/ARCHITECTURE.md) for
> the layer rules.

You are operating in a **Wails v3 (Go + TypeScript)** desktop app repository
engineered for **subagent-driven development**.

Before taking any action, read:
1. `./docs/agents/WAILS_V3_RULES.md` (pinned v3.0+ APIs — **never** emit Wails v2 code).
2. `./docs/agents/ARCHITECTURE.md` (strict layer boundaries & write-ownership rules).

---

## Subagent Execution Mode (Day-to-Day Development)

Every feature or bugfix MUST follow **Contract-First Parallelism** and **Red-Green TDD**:

1. **Contract Ticket First:**
   - Any change crossing Go <-> TypeScript starts by editing `internal/bridge/dto.go` and `internal/bridge/*_service.go` signatures, then running:
     ```bash
     wails3 generate bindings -ts -i -clean
     ```
   - Never hand-edit files inside `frontend/bindings/`.

2. **Strict Write-Ownership (Parallel Subagents):**
   - **Core/API Subagent:** Writes ONLY to `internal/core/**` and `cmd/**` (for core-coupled tooling like `migrate-gen`). Zero Wails imports allowed.
   - **Platform Subagent:** Writes ONLY to `internal/platform/**`. Must maintain `//go:build server` or `!windows` stubs so Linux builds never break.
   - **Bridge/Contract Subagent:** Writes ONLY to `internal/bridge/**` + regenerates `frontend/bindings/**`.
   - **UI Feature Subagent:** Writes ONLY to `frontend/src/features/<feature>/**` and `frontend/src/lib/**`. Imports types strictly from `frontend/bindings/`.
   - **E2E/QA Subagent:** Writes ONLY to `tests/e2e/**`. Tests against `go build -tags server`.

3. **Mandatory Verification Gate:**
   - Before marking any ticket complete, the subagent MUST run:
     ```bash
     wails3 task verify
     ```
   - If `git diff --exit-code frontend/bindings` fails, bindings are stale — regenerate or flag a contract mismatch.
