# Increment 671 — Composite delimiter boundary matrix fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `parser`
- Scope: bounded matrix fuzzing across Array, Procedure, and Dictionary delimiters, including valid closes, mismatched closes, explicit EOF, and absent EOF.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Acceptance criteria:
  - [ ] Add a bounded fuzz target selecting opener kind, terminator kind, and EOF representation.
  - [ ] Cover all three composite opener kinds and all three closing delimiter kinds.
  - [ ] Verify valid matching close succeeds and consumes EOF.
  - [ ] Verify mismatched close and EOF truncation report the exact error and source position.
  - [ ] Verify failed composite parsing rolls cursor back to the top-level opener and restores depth.
  - [ ] Verify repeated Parse returns the identical cached Program/error and leaves state unchanged.
  - [ ] Keep tests in `parser/parser_test.go`; no production changes unless a reproducible defect is exposed.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record formatting, focused/full tests, fuzz, race, and coverage accurately.
- CI policy: CI failures do not block independent increments.
