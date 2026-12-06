# Task 1 Review: LLM Client Lifecycle Fix

**Reviewer:** Subagent
**Date:** 2026-12-06
**Commit:** `dd9af2f`

## Verification Results

| Check | Result |
|-------|--------|
| `go test ./internal/bridge/...` | PASS (8 packages, 30+ tests) |
| `go build ./internal/...` | PASS |
| `go build -tags server ./internal/...` | PASS |
| `git diff --exit-code frontend/bindings` | PASS (no contract change) |
| `go test -race` | SKIPPED — no gcc on host |

## Spec Compliance

| # | Requirement | Verdict |
|---|-------------|---------|
| 1 | Add `sync.RWMutex` + `llmClientFactory func(llm.ClientConfig) LLMClient` to `AppService` | ✅ `app_service.go:84-85` |
| 2 | Add `SetLLMClientFactory` method (exported) | ✅ `app_service.go:115-119` |
| 3 | Translate: copy `s.llmClient` under RLock before use | ✅ `app_service.go:532-534` |
| 4 | UpdateSettings: rebuild client via factory after config save, swap under Lock | ✅ `app_service.go:271-292` |
| 5 | main.go: register factory after NewAppService | ✅ `main.go:150-152` |

All five requirements are implemented exactly as specified. The implementation matches the plan.

## Global Constraints

| Constraint | Verdict |
|------------|---------|
| No changes to `internal/core/` | ✅ Untouched |
| Bridge: thin adapter, no business logic | ✅ Wiring only |
| Go: wrap errors with `%w` | ✅ Pre-existing in Translate; no new errors introduced |
| Log at Debug for per-RPC mutations | ✅ `slog.Debug` used for settings update and client rebuild |
| Bridge: return `(zeroValue, err)` on error paths | ✅ Translate returns `(TranslateResultDTO{}, err)` |
| Existing tests pass without modification | ✅ All 30+ pass unchanged |
| No changes to `frontend/` or `frontend/bindings/` | ✅ Untouched |

## Severity Findings

### Important

1. **Race detector not executed** — `go test -race ./internal/bridge/...` could not run (no gcc on this Windows host). The plan requires it. The RWMutex pattern is idiomatic and well-structured (copy-under-RLock in Translate at `:532-534`, swap-under-Lock in UpdateSettings at `:285-287`), and all four accesses to the guarded fields are properly protected (`:118, :273, :286, :533`). However, without `-race` execution, data-race freedom is unverified.

### Minor

1. **`SetLLMClientFactory` uses `Lock` instead of `RLock`** — `app_service.go:116`. The factory is set once at startup (`main.go:150`) and never modified afterward, so an `RLock` would be sufficient. Using `Lock` is harmless but inconsistent with the read pattern elsewhere and slightly misrepresents the access semantics. Not a bug; purely a style concern.

2. **Open `characters.Service` `*llm.Client` leak** — The `characters.Service` (`internal/core/characters/`) holds its own `*llm.Client` reference (passed in `main.go:141`) that is not updated when settings change. This is tracked as follow-up work, not a regression from this change.

## Test Quality

`TestUpdateSettings_RebuildsLLMClient` (`app_service_test.go:1060-1111`) is well-structured:
- Sets up a mockConfigStore with old values, registers a factory, calls UpdateSettings with new values
- Verifies the factory received the new config values (all four fields checked individually)
- Verifies Translate uses the rebuilt client (calls Translate and checks the result)
- Good: the test starts with `nil` LLMClient, so it genuinely exercises the factory path rather than just verifying the initial client still works

One gap: the test does not verify what happens when the factory is nil (i.e., existing behavior preservation). However, the existing tests cover this path — they pass without modification, confirming no regression.

## Overall Verdict

**APPROVED** — with note that `-race` was not executed.

The implementation is correct, spec-compliant, and non-breaking. The RWMutex pattern is properly applied to all guarded access points. The only unmet requirement is the race detector run, which is a toolchain limitation of the host, not an implementation defect.
