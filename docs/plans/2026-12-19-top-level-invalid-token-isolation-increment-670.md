# Increment 670 — Top-level invalid token isolation fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; execution pending
- Module: `parser`
- Scope: valid prefix objects followed by malformed top-level tokens and EOF-boundary violations.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Acceptance criteria:
  - [x] Add bounded fuzz coverage for illegal and unknown top-level token kinds after valid objects.
  - [x] Cover a token appearing after EOF as a separate boundary mode.
  - [x] Assert exact error message and source position for each failure mode.
  - [x] Assert no partial Program is returned and the cursor reflects the failing token / consumed EOF boundary.
  - [x] Assert repeated Parse returns the identical cached error and preserves parser state.
  - [x] Keep all tests in `parser/parser_test.go`.
  - [x] Update plan, development plan, status, and development log.
  - [x] Record formatting, focused/full tests, fuzz, race, and coverage accurately; do not claim unexecuted checks.
- CI policy: CI failures do not block independent development increments.

- Implementation: `parser/parser_test.go`, `FuzzParserTopLevelInvalidTokenIsolation`.
- Three bounded modes: illegal token, unknown token kind, and a trailing token after EOF; each follows a valid atom and a valid composite.
- Verifies exact error message/position, nil partial Program, expected cursor/depth, and cached error identity/state.
- Test commit: `e9fc0da2d95548a45df41434c9bff46afc708e44`.
- Local gofmt, focused/full tests, active fuzzing, race testing, and coverage have not been executed; no pass is claimed.
- GitHub Actions for test commit `e9fc0da2d95548a45df41434c9bff46afc708e44`: Go CI run 50444952975 and Runner Diagnostic run 50444953018 failed; both job records expose empty step lists, so the cause is unconfirmed. CI failure does not block the next independent increment.
