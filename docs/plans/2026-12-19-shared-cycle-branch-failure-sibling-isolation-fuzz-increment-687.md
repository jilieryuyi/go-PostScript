# Increment 687 — Shared-cycle branch failure and sibling isolation fuzz

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `parser`
- Goal: verify a depth failure in one branch of a shared array does not leak recursion-path state or prevent an independent parse of a sibling branch.
- Graph: a deep root reaches shared array A through a bridge; a shallow root reaches A directly. A contains a cycle branch and a separate nested-array sibling containing a scalar.
- Test placement: existing `parser/parser_test.go`; no new test file.
- Acceptance:
  - [ ] Fuzz maxDepth around the shallow/deep entry boundary.
  - [ ] Confirm deep traversal fails while shallow traversal succeeds at the separating boundary.
  - [ ] Confirm the cycle-closing depth error is reported and caller path marks are restored.
  - [ ] Confirm the sibling branch remains independently parseable after failure.
  - [ ] Confirm successful traversal materializes both branches and the scalar value.
  - [ ] Exercise failure-then-success and success-then-failure order using a shared path map.
  - [ ] Verify source positions and independent scalar parsing.
  - [ ] Update plan, development log, and status.
  - [ ] Record CI and test execution honestly; CI failure does not block development.
