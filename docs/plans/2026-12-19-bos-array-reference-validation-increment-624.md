# Increment 624 — BOS array-reference validation boundaries

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: lock down array-reference validation at the object-record/character-data boundary, byte alignment, and the special empty-array encoding.
- Test placement: extend `lexer/lexer_test.go`; no new test file.
- Production changes: only if a regression case exposes a defect.
- Acceptance criteria:
  - [ ] Reject non-empty array references with unaligned byte offsets.
  - [ ] Reject references that fall into character-data bytes rather than the object-record region.
  - [ ] Preserve the specified empty-array behavior where the value/offset field is disregarded.
  - [ ] Exercise all four BOS encodings with grouped table-driven tests.
  - [ ] Record local test and CI outcomes independently; CI failures do not block further increments.
