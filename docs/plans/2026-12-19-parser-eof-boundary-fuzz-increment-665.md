# Increment 665 — Parser EOF boundary state fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Planned; implementation pending
- Module: `parser`
- Scope: systematically fuzz complete, missing, duplicated, and trailing EOF token layouts around bounded valid integer-token prefixes.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Production changes: only if a reproducible parser defect is exposed.
- Acceptance criteria:
  - [ ] Add a bounded fuzz target generating up to 64 valid integer tokens with deterministic source positions.
  - [ ] Cover exactly one terminal EOF, no EOF, duplicate EOF, and non-EOF token(s) after EOF.
  - [ ] Assert successful AST node count and values for the valid terminal-EOF case.
  - [ ] Assert exact SyntaxError message, position, and cursor for each invalid EOF layout.
  - [ ] Assert repeated Parse returns the identical cached error and does not move the cursor.
  - [ ] Ensure the target never panics for arbitrary fuzz bytes and does not rely on sleeps.
  - [ ] Keep tests in `parser/parser_test.go`; no production change unless a defect is found.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record actual gofmt, focused/full tests, active fuzzing, race, and coverage status without claiming unexecuted checks.
- CI policy: CI/runner failures do not block subsequent independent increments.
