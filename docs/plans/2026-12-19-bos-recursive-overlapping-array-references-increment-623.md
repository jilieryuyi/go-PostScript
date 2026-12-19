# Increment 623 — BOS recursive and overlapping array references

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: verify that BOS array references preserve graph structure when references point back into the top-level record range and when multiple ranges overlap.
- Test placement: extend the existing `lexer/lexer_test.go`; do not create another test file.
- Production changes: only if the new cases expose a decoding defect.
- Acceptance criteria:
  - [ ] Cover self-referential and mutually/partially overlapping array-reference ranges.
  - [ ] Verify references remain flat offset/length descriptors and are not recursively expanded or copied.
  - [ ] Verify referenced object records and top-level metadata remain unchanged.
  - [ ] Exercise all four BOS byte-order/native-real token encodings.
  - [ ] Run formatting and focused/full Go tests if an execution environment is available; otherwise state clearly that tests were authored but not run.
  - [ ] Record CI result independently; CI failure or unavailable diagnostics must not block the next increment.
