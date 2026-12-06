# AGENTS.md — Executable Bootstrap & Subagent Operating Manual

> **For humans:** This template uses a 3-layer Go architecture (core → bridge
> → platform) with React UI. You can ignore the subagent workflow section —
> it's for teams using AI coding assistants. Read
> [GETTING_STARTED.md](../GETTING_STARTED.md) to begin, and
> [ARCHITECTURE.md](ARCHITECTURE.md) for the layer rules.

You are operating in a **Wails v3 (Go + TypeScript)** desktop companion app repository engineered for **subagent-driven development**.

Before taking any action, read:
1. `./docs/agents/WAILS_V3_RULES.md` (pinned v3.0+ APIs — **never** emit Wails v2 code).
2. `./docs/agents/ARCHITECTURE.md` (strict layer boundaries & write-ownership rules).

---

## Quick Start (Template Users)

If you just forked or cloned this template, run the one-command bootstrap to personalize it:

```bash
./bootstrap.sh <app-name> <module-path>
```

This replaces all placeholder values (`changeme`, `gui-template`), regenerates TypeScript bindings, and runs the full verification gate. Example:

```bash
./bootstrap.sh my-app github.com/me/my-app
```

Once bootstrap passes (all checks green), the repository is ready for development — proceed to Phase 0 below.

---

## Phase 0: Detect Repository State

Check whether `go.mod` contains `module changeme` at the repository root.
- **If it DOES (module is `changeme`):** Execute **Bootstrap Mode (Phase 1 -> Phase 2)** below.
- **If it DOES NOT (already bootstrapped):** Skip to **Subagent Execution Mode** below.

---

## Phase 1: Environment Check & Project Inputs (Bootstrap Mode)

1. Verify local prerequisites by running:
   ```bash
   go version        # Requires Go 1.26+
   node -v           # Requires Node 20+
   wails3 version    # Requires Wails v3.0.0+
   ```
   - If `wails3` is missing, inform the user they can install it via:
     `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`
   - Do not proceed past a missing toolchain without informing the user.

2. Gather missing project parameters (if the user has not already supplied them in chat, ask **once** concisely; otherwise use defaults):
   - **App Name** (slug, e.g., `companion-app`)
   - **Frontend Framework** (default: `react`; supported TypeScript defaults: `react`, `svelte`, `vue`, `vanilla`)
   - **Target API / Core Purpose** (optional at bootstrap — can start with the included `HealthService` vertical slice)

---

## Phase 2: Automated Bootstrap Sequence

Execute these steps in order and verify each step succeeds before moving on:

1. **Scaffold fresh Wails v3 skeleton** into a temporary directory so `go.mod`, `build/`, and `frontend/` match the installed `wails3` CLI version:
   ```bash
   wails3 init -n <app-name> -t <framework> -d ./.wails-init-tmp
   ```
   Move the generated files (`go.mod`, `go.sum`, `main.go`, `Taskfile.yml`, `build/`, `frontend/`, etc.) into the repository root without overwriting `AGENTS.md`, `docs/`, or `templates/`, then delete `./.wails-init-tmp` and any default `greetservice.go`.

   > **Guard:** If `go.mod` already has a non-`changeme` module path, skip scaffolding — the template has already been bootstrapped.

2. **Install the 3-layer Go structure** using `./templates/go/` as reference:
   - Create `internal/core/health/service.go` and `internal/core/health/service_test.go` (pure Go, **zero** Wails imports).
   - Create `internal/platform/platform.go`, `internal/platform/tray_windows.go`, and `internal/platform/tray_stub.go`.
   - Create `internal/bridge/dto.go` and `internal/bridge/app_service.go` wrapping `internal/core/health`.
   - Update `main.go` using `./templates/go/main.example.go` (replace the module path with the real module path from `go.mod`).

3. **Generate TypeScript interface bindings**:
   ```bash
   wails3 generate bindings -ts -i -clean
   ```

4. **Wire frontend test & adapter plumbing**:
   - Inside `frontend/`, install `vitest`, `@testing-library/react` (or framework equivalent), and `jsdom` if not present, and add `"test": "vitest"` to `frontend/package.json`.
   - Create `frontend/src/lib/api-adapter.ts` re-exporting from `../bindings/` so UI components never import raw bindings directly without a mockable seam.
   - Create one starter feature slice (`frontend/src/features/health/`) with a passing Vitest component test.

5. **Wire deterministic verification & CI**:
   - Merge `./templates/Taskfile.verify.yml` tasks (`test:go`, `check:bindings`, `test:frontend`, `test:e2e`, `verify`) into the root `Taskfile.yml`.
   - Copy `./templates/github-ci.yml` to `.github/workflows/ci.yml`.
   - Copy `./templates/playwright.config.ts` to `./playwright.config.ts` and `./templates/e2e.smoke.spec.ts` to `./tests/e2e/smoke.spec.ts`. Install Playwright dev dependency at repo root (`npm init -y && npm i -D @playwright/test`) if E2E is enabled locally.
   - Remove the `./templates/` directory once all files are wired and verified.

6. **Run the green-baseline gate**:
   ```bash
   wails3 task verify
   ```
   Do **not** report bootstrap complete until `test:go`, `check:bindings`, `test:frontend`, and (if Playwright is installed) `test:e2e` all pass with exit code `0`.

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
   - **Core/API Subagent:** Writes ONLY to `internal/core/**`. Zero Wails imports allowed.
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
