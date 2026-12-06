# Contributing

## Pre-commit Checklist

Before pushing, run `wails3 task verify`. This runs the full verification gate: Go tests, vet (gofmt), govulncheck, TypeScript binding generation consistency check, and frontend tests. If it passes, your change is safe to push.

## Running Tests

- **Go unit tests:** `go test ./internal/...`
- **Go vet + tests (full suite):** `wails3 task test:go`
- **Frontend tests:** `cd frontend && npm test`

## Architecture

This repo uses a strict three-layer architecture (core → bridge → platform). Read `docs/agents/ARCHITECTURE.md` for the layer rules and write-ownership boundaries before touching any Go code.

## Database Changes

All schema changes require a timestamped migration file. Use `go run ./cmd/migrate-gen "description"` to create one under `internal/core/db/migrations/`. Migrations run transactionally in timestamp order on every `db.Open()`. Never add tables directly to existing SQL files or to Go source. See `docs/DB_MIGRATIONS.md` for the full workflow.

## Roadmap

Planned features and known gaps are tracked as [GitHub Issues](https://github.com/RGonzalezTech/rp-companion/issues).

## Branch Naming

- Features: `feature/<thing>` (e.g., `feature/dark-mode`)
- Fixes: `fix/<thing>` (e.g., `fix/tray-crash-on-sleep`)

## Commit Convention

- `docs:` for documentation
- `feat:` for new features
- `fix:` for bug fixes
- `test:` for test-only changes
- `chore:` for build/tooling

## Contract-First Rule

If you change a Go struct that is exported to TypeScript, edit `internal/bridge/dto.go` first, then run `wails3 generate bindings -ts -i -clean` and commit the regenerated bindings. Never hand-edit files inside `frontend/bindings/` — they are overwritten by the generator on every run.
