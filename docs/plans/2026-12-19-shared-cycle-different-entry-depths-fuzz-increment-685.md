# Increment 685 — Shared cycle entered from roots at different depths

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `parser`
- Goal: verify shared cyclic arrays are expanded consistently when independent roots reach the same cycle at different recursion depths.
- Topology: shallow root enters cycle node A directly; deep root passes through a bridge array before entering A. A and B form a cycle and both reference the same empty array object.
- Test placement: existing `parser/parser_test.go`; no new test file.
- Acceptance:
  - [ ] Fuzz the shared empty-array offset over all legal sequence boundaries.
  - [ ] Shallow and deep roots reach the same cycle through different depths.
  - [ ] Verify finite cycle closure and repeated empty-array siblings.
  - [ ] Verify both root traversal orders produce expected trees.
  - [ ] Verify caller path marks are restored after each traversal.
  - [ ] Verify independent scalar value and source positions.
  - [ ] Update plan, development log, and status.
  - [ ] Record tests and CI accurately; CI failure does not block development.
