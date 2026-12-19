# Increment 667 — Sequential composite failure isolation fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Planned; implementation pending
- Module: `parser`
- Scope: fuzz a valid first top-level composite followed by a malformed second composite, verifying failure isolation and cached parser state.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Production changes: only if a reproducible defect is exposed.
- Acceptance criteria:
  - [ ] Add a bounded fuzz target generating two sequential top-level composites across Array, Procedure, and Dictionary.
  - [ ] Ensure the first composite is valid and the second fails through an illegal token or mismatched closer.
  - [ ] Verify the error points to the second composite's offending token.
  - [ ] Verify the failed second composite rolls the cursor back to its own opener, not the beginning of the stream.
  - [ ] Verify depth returns to zero after failure.
  - [ ] Verify repeated Parse returns the identical cached error and preserves cursor/depth.
  - [ ] Keep tests in `parser/parser_test.go`; no extra test file.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record actual formatting, focused/full tests, active fuzzing, race, and coverage status without claiming unexecuted checks.
- CI policy: CI/runner failures do not block subsequent independent increments.
