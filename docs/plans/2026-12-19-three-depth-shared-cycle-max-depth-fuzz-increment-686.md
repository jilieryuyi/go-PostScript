# Increment 686 — Three-depth shared cycle and max-depth boundary fuzz

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; execution pending
- Module: `parser`
- Goal: exercise one shared cycle through three root paths with different entry depths and verify the exact depth boundary.
- Topology: direct root enters A at depth 2; a one-bridge root enters A at depth 3; a two-bridge root enters A at depth 4. A references B, an empty array, and a scalar; B references A.
- Test placement: existing `parser/parser_test.go`; no new test file.
- Acceptance:
  - [x] Fuzz maxDepth around the three entry-depth thresholds.
  - [x] Fuzz the empty-array offset over all legal sequence boundaries.
  - [x] Assert success/failure for each root using the cycle-closing depth rule.
  - [x] Verify successful trees preserve the empty and scalar siblings.
  - [x] Verify path marks restore after both successful and failed traversals.
  - [x] Verify all root orders produce the same per-root outcome.
  - [x] Verify independent scalar value and source positions.
  - [x] Update plan, development log, and status.
  - [x] Record tests and CI accurately; CI failure does not block development.

- Implementation: `FuzzBinaryObjectNodeThreeDepthSharedCycleMaxDepthBoundary` in `parser/parser_test.go`.
- Three roots enter the same A/B cycle at depths 2, 3, and 4. The cycle includes a zero-length array and an integer sibling.
- Fuzzes maxDepth 2..6 and empty-reference offsets 0..10; expected success is based on the cycle-closing reference depth (entry depth + 2).
- Checks forward/reverse root orders, success and failure path restoration, successful tree shape, and an independent scalar.
- No production changes and no additional test file.
- Test commit: `ac8ef4194d44013901c861d05374075ef783ca62`.
- Static source review complete. gofmt, Go tests, active fuzzing, race, vet, and coverage were not executed; no pass is claimed.
