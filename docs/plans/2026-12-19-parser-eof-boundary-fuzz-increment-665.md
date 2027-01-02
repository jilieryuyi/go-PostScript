# Increment 665 — Parser EOF boundary state fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; execution pending
- Module: `parser`
- Scope: systematically fuzz complete, missing, duplicated, and trailing EOF token layouts around bounded valid integer-token prefixes.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Production changes: only if a reproducible parser defect is exposed.
- Acceptance criteria:
  - [x] Add a bounded fuzz target generating up to 64 valid integer tokens with deterministic source positions.
  - [x] Cover exactly one terminal EOF, no EOF, duplicate EOF, and non-EOF token(s) after EOF.
  - [x] Assert successful AST node count and values for the valid terminal-EOF case.
  - [x] Assert exact SyntaxError message, position, and cursor for each invalid EOF layout.
  - [x] Assert repeated Parse returns the identical cached error and does not move the cursor.
  - [x] Ensure the target never panics for arbitrary fuzz bytes and does not rely on sleeps.
  - [x] Keep tests in `parser/parser_test.go`; no production change unless a defect is found.
  - [x] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record actual gofmt, focused/full tests, active fuzzing, race, and coverage status without claiming unexecuted checks.
- CI policy: CI/runner failures do not block subsequent independent increments.

- Implementation: `parser/parser_test.go`, `FuzzParserEOFBoundaryLayouts`.
- Fuzz input is capped at 65 bytes: one selector byte and up to 64 integer values. The four generated layouts are terminal EOF, missing EOF, duplicate EOF, and a non-EOF token after EOF.
- Checks successful AST values/count, exact failure message/position/cursor, cached error identity, and cursor stability after repeated calls.
- Test commit: `2ed7a8744fd28213b883f7b474587fb2a4dc2a88`.
- Local gofmt, focused/full tests, active fuzzing, race testing, and coverage have not been executed; no pass is claimed.

- GitHub Actions for test commit `2ed7a8744fd28213b883f7b474587fb2a4dc2a88`: Go CI run 2469 and Runner Diagnostic run 2083 failed. Both job records have `steps=null` and no job log URL; cause is unconfirmed. No CI pass is claimed.
- Local gofmt, tests, fuzz execution, race testing, and coverage remain unexecuted.
