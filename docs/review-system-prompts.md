# Code Review: System Prompt Port (PR #17)

**Reviewer:** Hermes Agent
**Date:** 2025-12-06
**Base:** b95ae35
**Head:** 852e45c
**Files changed:** 2 (`internal/bridge/app_service.go`, `internal/bridge/app_service_test.go`)
**Verdict:** Approve with minor formatting notes (see items #1 and #2 below)

---

## Summary

The PR ports battle-tested system prompts from `rp_translator/llm/llm.py` into the Go `buildTranslateSystemPrompt` function. The port is substantially correct — identity framing, core translation instructions, and emote anti-patterns all match the Python reference. All existing tests pass. Two formatting divergences from the Python gold standard exist in the emote block; neither is functionally breaking, but both should be aligned for full fidelity.

---

## Issues Found

### #1 — Emote paragraph: Go inserts line breaks where Python uses a single continuous line (LOW)

**Where:** `app_service.go:421–426`

**What:** The Python `EMOTE_MODE_INSTRUCTION` builds the first paragraph as a single line via adjacent-string concatenation (no `\n` between fragments). Go adds `\n` after each `WriteString` call, producing 6 short lines instead of 1 continuous paragraph.

**Python output (one line):**
```
EMOTE MODE: The text below describes an ACTION the character is performing, not speech. Rewrite it as a single line of third-person /em narrative -- physical description, not dialogue. The character is the actor; %t is the target, never the actor. Write in the character's voice and tone. No quotes, no 'says,' no '(He does X)' parentheticals. Game codes (%t, %f, %n) pass through unchanged.
```

**Go output (6 lines):**
```
EMOTE MODE: The text below describes an ACTION the character is performing,
not speech. Rewrite it as a single line of third-person /em narrative --
physical description, not dialogue. The character is the actor; %t is the
target, never the actor. Write in the character's voice and tone.
No quotes, no 'says,' no '(He does X)' parentheticals.
Game codes (%t, %f, %n) pass through unchanged.
```

**Why it matters:** The Python format is the proven gold standard. While most LLMs handle both formats, the intentional single-line structure in Python may affect how smaller/weaker models parse the block as one instruction unit. Since the stated goal is to replicate the Python prompts verbatim for better performance, this formatting should match.

**Fix:** Remove the `\n` from lines 421–425. Use a single `WriteString` call for the entire emote paragraph (lines 421–426 combined), or chain `WriteString` calls without interspersed `\n`:

```go
sb.WriteString("EMOTE MODE: The text below describes an ACTION the character is performing, not speech. Rewrite it as a single line of third-person /em narrative -- physical description, not dialogue. The character is the actor; %t is the target, never the actor. Write in the character's voice and tone. No quotes, no 'says,' no '(He does X)' parentheticals. Game codes (%t, %f, %n) pass through unchanged.\n")
```

---

### #2 — Third emote example broken across two lines (LOW)

**Where:** `app_service.go:431–432`

**What:** The Python example `"combs fingers through %t's hair" -> "gently runs their fingers through %t's hair."` is one line (adjacent strings `"..." "..."` concatenated). The Go version splits it across two `WriteString` calls with a `\n` after the arrow:

```go
sb.WriteString("\"combs fingers through %t's hair\" ->\\n")       // line 431
sb.WriteString("\"gently runs their fingers through %t's hair.\"\\n") // line 432
```

This produces:
```
"combs fingers through %t's hair" ->
"gently runs their fingers through %t's hair."
```

Instead of Python's single line:
```
"combs fingers through %t's hair" -> "gently runs their fingers through %t's hair."
```

**Why it matters:** Inconsistent example formatting — the other 3 examples are single-line `before -> after`, but this one spans two lines. The model may interpret this as a different format.

**Fix:** Join lines 431–432 into a single `WriteString` call without the intermediate `\n`:

```go
sb.WriteString("\"combs fingers through %t's hair\" -> \"gently runs their fingers through %t's hair.\"\n")
```

---

### #3 — "Game codes" instruction duplicated in emote mode (NOTE — matching Python)

**Where:** `app_service.go:416` and `app_service.go:426`

The base prompt ends with `Game codes (%t, %f, %n) pass through unchanged.` (line 416) and the emote block repeats the same instruction (line 426). The Python reference does the same (`SYSTEM_PROMPT_TEMPLATE` and `EMOTE_MODE_INSTRUCTION` both contain it). Not a bug — the emote block is designed to be self-contained for when it's appended. Token-inefficient but not incorrect.

**Action:** None required. This matches Python exactly.

---

### #4 — Test gap: emote instruction content not fully verified (LOW)

**Where:** `app_service_test.go:582`

`TestTranslate_EmoteMode` only checks `strings.Contains(capturedPrompt, "EMOTE MODE")`. It does not verify:
- Anti-pattern instructions are present ("No quotes", "no 'says,'", "no parentheticals")
- Examples are present
- The `%t is the target, never the actor` guidance

`TestTranslate_SystemPromptContainsIdentity` checks 8 required phrases for the base prompt, which is good. The emote test should have similar coverage.

**Action:** Add a few more substring checks to `TestTranslate_EmoteMode` for the anti-patterns and examples.

---

## Strengths

- **Identity framing** matches Python exactly: `"Thrall, a Orc Shaman."` (the `a Orc` grammar oddity is pre-existing in Python, not a regression).
- **Core translation instruction** matches Python verbatim in content and line breaks.
- **Voice example arrow** changed from Unicode `→` to ASCII `->`, matching Python.
- **Emote anti-patterns** are all present: `No quotes, no 'says,' no '(He does X)' parentheticals`.
- **All 4 examples** from Python are included.
- **Go-specific handling** of empty backstory/notes/voice examples is correct (and arguably better than Python's always-emit approach).
- **Comments** explaining rationale for each prompt section are helpful for future maintainers.
- **All tests pass** — no regressions.
- **No nil/panic risks** — `strings.Builder` is safe, no pointer dereferences without guards.

---

## What's Not a Problem

- `"a Orc"` vs `"an Orc"` — pre-existing in Python, not introduced here.
- `"You talk like this:"` header skipped when no voice examples — Go's behavior is better than Python's always-emit.
- Empty `Backstory:`/`Notes:` lines skipped — Go's behavior is better.
- The backwards line `\n\n` before emote block matches Python's `"\n\n" + EMOTE_MODE_INSTRUCTION`.
- Em dash `—` in `"into your voice — do NOT reply"` matches Python exactly.
