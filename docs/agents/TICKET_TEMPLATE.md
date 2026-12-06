# Ticket: [TICKET-ID] <Short Action Title>

- **Role:** `Contract Agent` | `Core/API Agent` | `Platform Agent` | `UI Feature Agent` | `E2E/QA Agent`
- **Depends On:** `[NONE]` or `[TICKET-IDs that must be merged first]`
- **Allowed Write Paths:**
  - `<path/glob>`
- **Read-Only Context:**
  - `docs/agents/WAILS_V3_RULES.md`
  - `docs/agents/ARCHITECTURE.md`
  - `<relevant contract or test files>`

## Goal
<1-3 sentences describing the exact behavior to implement.>

## Red-Green TDD Acceptance Criteria
1. Write failing unit/component/E2E test(s) first asserting:
   - <Criterion 1>
   - <Criterion 2>
2. Implement the minimal code inside Allowed Write Paths to turn tests green.
3. Confirm zero edits outside Allowed Write Paths (`git status`).

## Required Verification Gate
Run and paste the passing exit status of:
```bash
wails3 task verify
```
