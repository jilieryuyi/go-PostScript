# Increment 630 — BOS array-reference graph boundaries

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: validate BOS array references as a graph of record ranges, including nested references, shared targets, overlapping ranges, cycles, and data-region boundaries.
- Test placement: extend the existing `lexer/lexer_test.go`; do not add a new test file.
- Production changes: only if test cases expose a concrete decoder defect.
- Acceptance criteria:
  - [ ] Verify multi-level array references preserve exact record offsets and lengths.
  - [ ] Verify multiple arrays may share a target range.
  - [ ] Verify overlapping array ranges and self-/mutually-referential arrays are handled without recursive traversal or panic.
  - [ ] Verify array references cannot enter or cross the character-data region.
  - [ ] Verify zero-length arrays disregard arbitrary offsets while non-empty arrays enforce alignment and bounds.
  - [ ] Record validation availability honestly; CI failure or absence must not block the next increment.
