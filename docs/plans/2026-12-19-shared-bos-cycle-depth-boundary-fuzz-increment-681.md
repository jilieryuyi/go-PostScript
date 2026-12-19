# Increment 681 — Shared BOS cycle depth boundary fuzz

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; execution pending
- Module: `parser`
- Goal: exercise exact maxDepth boundaries for two distinct roots entering a shared two-node cycle.
- Existing tests cover shared-cycle contamination and depth behavior; this increment adds bounded fuzzing around the exact success/failure threshold.
- Test placement: existing `parser/parser_test.go`; no new test file.
- Acceptance:
  - [x] Deterministic bounded seeds exercise depth just below, exactly at, and just above the cycle-closing threshold.
  - [x] Both roots produce equivalent finite trees at accepted depths.
  - [x] Both roots return the exact depth SyntaxError and source position when over limit.
  - [x] Caller-owned path marks survive success, failure, and retry.
  - [x] An unrelated scalar remains parseable after a depth failure.
  - [x] Update plan, development log, and status.
  - [x] Record test/coverage execution honestly; CI does not block development.

- Implementation: `FuzzBinaryObjectNodeSharedCycleDepthBoundary` in `parser/parser_test.go`.
- Graph: two distinct roots converge on one shared two-node cycle. Fuzz selectors vary root depth and maxDepth around the exact cycle-closing threshold.
- Verifies finite cycle expansion at accepted depths; exact depth SyntaxError/position at rejected depths; path-map restoration; independent scalar parsing; deterministic retry.
- No production changes and no additional test file.
- Test commit: `384a5b8925052351a326a6a2009464f2167c0c2e`.
- Static review complete. gofmt, Go tests, active fuzzing, race, vet, and coverage were not executed; no pass is claimed.
- Push workflow lookup returned no workflow runs.
