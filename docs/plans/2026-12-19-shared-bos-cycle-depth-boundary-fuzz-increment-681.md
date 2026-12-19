# Increment 681 — Shared BOS cycle depth boundary fuzz

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `parser`
- Goal: exercise exact maxDepth boundaries for two distinct roots entering a shared two-node cycle.
- Existing tests cover shared-cycle contamination and depth behavior; this increment adds bounded fuzzing around the exact success/failure threshold.
- Test placement: existing `parser/parser_test.go`; no new test file.
- Acceptance:
  - [ ] Deterministic bounded seeds exercise depth just below, exactly at, and just above the cycle-closing threshold.
  - [ ] Both roots produce equivalent finite trees at accepted depths.
  - [ ] Both roots return the exact depth SyntaxError and source position when over limit.
  - [ ] Caller-owned path marks survive success, failure, and retry.
  - [ ] An unrelated scalar remains parseable after a depth failure.
  - [ ] Update plan, development log, and status.
  - [ ] Record test/coverage execution honestly; CI does not block development.
