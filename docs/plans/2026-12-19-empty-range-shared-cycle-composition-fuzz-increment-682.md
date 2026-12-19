# Increment 682 — Empty-range and shared-cycle composition fuzz

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `parser`
- Goal: fuzz valid zero-length array references at arbitrary legal object-table boundaries alongside a shared cyclic subgraph.
- Existing unit coverage checks selected empty-range and shared-cycle layouts; this increment varies empty-range offsets and scalar payloads while asserting independent traversal of shared roots.
- Test placement: existing `parser/parser_test.go`; no new test file.
- Acceptance:
  - [ ] Bounded deterministic seeds cover empty ranges at the start, interior, and end of the sequence.
  - [ ] Empty root materializes as an empty array and does not affect later shared-cycle traversal.
  - [ ] Two roots entering the shared cycle independently produce finite, structurally correct trees.
  - [ ] Caller-owned path marks survive all successful traversals.
  - [ ] Independent scalar parsing remains correct.
  - [ ] Update plan, development log, and status.
  - [ ] Record test/coverage execution honestly; CI does not block development.
