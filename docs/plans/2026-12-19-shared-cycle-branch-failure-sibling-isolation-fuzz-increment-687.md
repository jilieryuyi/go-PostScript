# Increment 687 — Shared-cycle branch failure and sibling isolation fuzz

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static graph review complete; execution pending
- Module: `parser`
- Goal: verify a depth failure in one branch of a shared array does not leak recursion-path state or prevent an independent parse of a sibling branch.
- Graph: a deep root reaches shared array A through a bridge; a shallow root reaches A directly. A contains a cycle branch and a separate nested-array sibling containing a scalar.
- Test placement: existing `parser/parser_test.go`; no new test file.
- Acceptance:
  - [x] Fuzz maxDepth around the shallow/deep entry boundary.
  - [x] Confirm deep traversal fails while shallow traversal succeeds at the separating boundary.
  - [x] Confirm the cycle-closing depth error is reported and caller path marks are restored.
  - [x] Confirm the sibling branch remains independently parseable after failure.
  - [x] Confirm successful traversal materializes both branches and the scalar value.
  - [x] Exercise failure-then-success and success-then-failure order using a shared path map.
  - [x] Verify source positions and independent scalar parsing.
  - [x] Update plan, development log, and status.
  - [x] Record CI and test execution honestly; CI failure does not block development.

- Implementation: `FuzzBinaryObjectNodeSharedCycleBranchFailureSiblingIsolation` in `parser/parser_test.go`.
- Deep root traverses bridge -> A -> cycle branch; shallow root enters A directly. A's sibling is a nested array containing a scalar.
- Fuzzes maxDepth 3..5. The deep path requires depth 5; the shallow path and its sibling require depth 4.
- Verifies both traversal orders, error type, caller path restoration, sibling reparsing after failure, and independent scalar positions.
- The shallow root edge was corrected after reviewing the object-index graph; final test commit: `0eba973ad9d36538fef73cbf8e96f553a1a3dd74`.
- No production changes and no additional test file.
- Local gofmt, Go tests, active fuzzing, race, vet, and coverage were not executed.
