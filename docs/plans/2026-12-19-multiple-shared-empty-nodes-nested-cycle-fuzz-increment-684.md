# Increment 684 — Multiple shared empty nodes nested in a cyclic graph

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `parser`
- Goal: exercise two distinct zero-length array objects shared by multiple roots and nested inside a cyclic object graph.
- Topology: both roots expand to [empty A, cycle]; the cycle expands to [empty B, back-edge node]; the back-edge node expands to [cycle-closing reference, empty B].
- Test placement: existing `parser/parser_test.go`; no new test file.
- Acceptance:
  - [ ] Fuzz both empty-reference offsets across all legal boundaries.
  - [ ] Both roots materialize the same expected nested shape independently.
  - [ ] Empty B is preserved both before and after the cycle-closing edge.
  - [ ] Cycle closure is finite and does not suppress its sibling empty node.
  - [ ] Caller path marks survive root order permutations and scalar parsing.
  - [ ] Verify independent scalar value and source positions.
  - [ ] Update plan, development log, and status.
  - [ ] Record tests/CI accurately; CI failure does not block development.
