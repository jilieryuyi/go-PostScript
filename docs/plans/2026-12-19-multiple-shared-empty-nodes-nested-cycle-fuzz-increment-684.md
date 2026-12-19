# Increment 684 — Multiple shared empty nodes nested in a cyclic graph

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; execution pending
- Module: `parser`
- Goal: exercise two distinct zero-length array objects shared by multiple roots and nested inside a cyclic object graph.
- Topology: both roots expand to [empty A, cycle]; the cycle expands to [empty B, back-edge node]; the back-edge node expands to [cycle-closing reference, empty B].
- Test placement: existing `parser/parser_test.go`; no new test file.
- Acceptance:
  - [x] Fuzz both empty-reference offsets across all legal boundaries.
  - [x] Both roots materialize the same expected nested shape independently.
  - [x] Empty B is preserved both before and after the cycle-closing edge.
  - [x] Cycle closure is finite and does not suppress its sibling empty node.
  - [x] Caller path marks survive root order permutations and scalar parsing.
  - [x] Verify independent scalar value and source positions.
  - [x] Update plan, development log, and status.
  - [x] Record tests/CI accurately; CI failure does not block development.

- Implementation: `FuzzBinaryObjectNodeMultipleSharedEmptyNodesNestedCycle` in `parser/parser_test.go`.
- Both roots share two distinct zero-length references; the second empty node appears on both sides of a cycle-closing edge.
- Replays root traversal in forward and reverse order using separate caller path maps; also checks an independent integer and token positions.
- No production changes and no additional test file.
- Test commit: `9bbd83c3d1b3fa2215b6211e98aebbd00c127df0`.
- Static review complete. gofmt, Go tests, active fuzzing, race, vet, and coverage were not executed; no pass is claimed.
