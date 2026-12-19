# Increment 634 — BOS array-reference target and record-region constraints

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: strengthen array-reference range invariants across top-level and subsidiary records, including empty ranges, terminal boundaries, shared targets, and cycles.
- Test placement: append cases to `lexer/lexer_test.go`; avoid new test files.
- Production changes: only when a test proves an incorrect behavior.
- Acceptance criteria:
  - [ ] Verify array references may target valid top-level and subsidiary record ranges.
  - [ ] Verify shared, nested, self-referential, and cyclic references remain representable.
  - [ ] Verify references ending exactly at the record-region boundary are accepted.
  - [ ] Verify references starting at or extending into the character-data region are rejected.
  - [ ] Verify zero-length array references disregard offsets consistently.
  - [ ] Record CI/local validation without treating CI failures as a blocker.
