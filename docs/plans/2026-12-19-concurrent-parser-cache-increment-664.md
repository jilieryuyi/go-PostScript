# Increment 664 — Concurrent Parse result and error cache guarantees

- Date: 2026-12-19
- Branch: `main`
- Status: Planned; implementation pending
- Module: `parser`
- Scope: verify the public `Parser.Parse` method safely publishes one cached result or error to concurrent callers.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Production changes: only if a reproducible synchronization or cache defect is found.
- Acceptance criteria:
  - [ ] Start many callers against the same Parser instance at one synchronization barrier.
  - [ ] Verify concurrent successful calls all receive the same non-nil Program pointer and nil error.
  - [ ] Verify concurrent failing calls all receive nil Program and the same non-nil SyntaxError pointer.
  - [ ] Verify the successful AST and failure message/position are correct.
  - [ ] Verify repeated calls after the concurrent phase still return the exact cached pointer/error.
  - [ ] Avoid sleeps and timing-dependent assertions; coordinate with channels and WaitGroup.
  - [ ] Keep tests in `parser/parser_test.go`; no production change unless tests expose a defect.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record actual formatting, focused/full tests, race tests, fuzz, and coverage status without claiming unexecuted checks.
- CI policy: CI/runner failures do not block subsequent independent increments.
