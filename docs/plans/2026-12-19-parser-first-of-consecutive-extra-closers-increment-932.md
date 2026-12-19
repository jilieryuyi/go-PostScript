# Increment 932 — first of consecutive extra closers

## Goal
Verify first-error precedence when different unexpected top-level composite closers appear consecutively after valid roots, including comment and CRLF trivia.

## Scope
- Extend existing `parser/parser_test.go`; no new test file.
- Put valid roots before a sequence of distinct extra closers.
- Assert the first closer is reported at its exact position and remains unconsumed; later closers must not replace the diagnostic.
- Verify cached error and parser state.
- No production changes unless a concrete defect is found.

## Checklist
- [x] Inspect existing unexpected top-level closer tests and parser cursor behavior.
- [x] Added `TestParseFirstOfConsecutiveExtraClosersWinsAfterValidRoots` to `parser/parser_test.go`.
- [ ] Update development plan, status, log, and this increment plan.
- [x] Checked push CI: Go CI #2826 and Runner Diagnostic #2440 failed; both jobs returned `steps=null` and `logs_url=null`, so root cause is unknown. CI failure did not block progress.
- [ ] Run Go formatting and tests when a Go runtime is available.

## Validation constraints
Do not claim tests or coverage passed without execution.
