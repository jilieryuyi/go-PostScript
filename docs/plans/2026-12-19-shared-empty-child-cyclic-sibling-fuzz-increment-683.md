# Increment 683 — Shared empty child with cyclic sibling graph fuzz

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `parser`
- Goal: verify two roots share the same zero-length array child while also traversing a cyclic sibling subgraph.
- This extends prior empty-range/cycle composition by making the empty array itself a shared object-table node, rather than parsing it only as an independent root.
- Test placement: existing `parser/parser_test.go`; no new test file.
- Acceptance:
  - [ ] Bounded deterministic seeds vary the shared empty reference across all legal object-table offsets.
  - [ ] Both roots contain an empty first child and equivalent finite cyclic second child.
  - [ ] The cyclic sibling preserves its scalar child and cycle-closing leaf.
  - [ ] Caller-owned path marks survive both root traversals.
  - [ ] Independent scalar parsing and token positions remain correct.
  - [ ] Update plan, development log, and status.
  - [ ] Record test/coverage execution honestly; CI does not block development.
