# Increment 666 — Mixed composite nesting depth fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Planned; implementation pending
- Module: `parser`
- Scope: fuzz mixed Array, Procedure, and Dictionary nesting against explicit maximum-depth boundaries.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Production changes: only if a reproducible defect is exposed.
- Acceptance criteria:
  - [ ] Add a bounded fuzz target with deterministic balanced composite token streams.
  - [ ] Exercise all three composite kinds and mixed nesting orders.
  - [ ] Verify parsing succeeds when nesting depth is at or below maxDepth.
  - [ ] Verify depth overflow reports the exact first disallowed opener position.
  - [ ] Verify failed outermost parse restores cursor and depth to their entry values.
  - [ ] Verify successful parse consumes all tokens and restores depth to zero.
  - [ ] Keep tests in `parser/parser_test.go`; no extra test file.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record actual formatting, focused/full tests, active fuzzing, race, and coverage status without claiming unexecuted checks.
- CI policy: CI/runner failures do not block subsequent independent increments.
