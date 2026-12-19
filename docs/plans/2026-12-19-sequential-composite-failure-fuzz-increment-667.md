# Increment 667 — Sequential composite failure isolation fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; execution pending
- Module: `parser`
- Scope: fuzz a valid first top-level composite followed by a malformed second composite, verifying failure isolation and cached parser state.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Production changes: only if a reproducible defect is exposed.
- Acceptance criteria:
  - [x] Add a bounded fuzz target generating two sequential top-level composites across Array, Procedure, and Dictionary.
  - [x] Ensure the first composite is valid and the second fails through an illegal token or mismatched closer.
  - [x] Verify the error points to the second composite's offending token.
  - [x] Verify the failed second composite rolls the cursor back to its own opener, not the beginning of the stream.
  - [x] Verify depth returns to zero after failure.
  - [x] Verify repeated Parse returns the identical cached error and preserves cursor/depth.
  - [x] Keep tests in `parser/parser_test.go`; no extra test file.
  - [x] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record actual formatting, focused/full tests, active fuzzing, race, and coverage status without claiming unexecuted checks.
- CI policy: CI/runner failures do not block subsequent independent increments.

- Implementation: `parser/parser_test.go`, `FuzzParserSequentialCompositeFailureIsolation`.
- Generates a valid first composite and a second malformed composite; both opener kinds are selected from Array, Procedure, and Dictionary.
- Failure modes are an illegal token or a mismatched closer. Verifies the exact offending-token position, rollback to the second opener (cursor 3), zero depth, cached error identity, and stable state after repeated Parse.
- Test commit: `f84a5473d1df8192095340b377f3299d9b12427c`.
- Local gofmt, focused/full tests, active fuzzing, race testing, and coverage have not been executed; no pass is claimed.

- GitHub Actions for test commit `f84a5473d1df8192095340b377f3299d9b12427c`: Go CI run 2471 and Runner Diagnostic run 2085 failed. Both job records have `steps=null` and no job log URL; failure cause is unconfirmed. No CI pass is claimed.
- Local gofmt, tests, active fuzzing, race testing, and coverage remain unexecuted.
