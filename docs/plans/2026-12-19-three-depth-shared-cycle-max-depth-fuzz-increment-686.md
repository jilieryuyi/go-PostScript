# Increment 686 — Three-depth shared cycle and max-depth boundary fuzz

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `parser`
- Goal: exercise one shared cycle through three root paths with different entry depths and verify the exact depth boundary.
- Topology: direct root enters A at depth 2; a one-bridge root enters A at depth 3; a two-bridge root enters A at depth 4. A references B, an empty array, and a scalar; B references A.
- Test placement: existing `parser/parser_test.go`; no new test file.
- Acceptance:
  - [ ] Fuzz maxDepth around the three entry-depth thresholds.
  - [ ] Fuzz the empty-array offset over all legal sequence boundaries.
  - [ ] Assert success/failure for each root using the cycle-closing depth rule.
  - [ ] Verify successful trees preserve the empty and scalar siblings.
  - [ ] Verify path marks restore after both successful and failed traversals.
  - [ ] Verify all root orders produce the same per-root outcome.
  - [ ] Verify independent scalar value and source positions.
  - [ ] Update plan, development log, and status.
  - [ ] Record tests and CI accurately; CI failure does not block development.
