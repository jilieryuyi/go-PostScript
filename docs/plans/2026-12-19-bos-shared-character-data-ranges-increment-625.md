# Increment 625 — BOS shared character-data ranges

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: verify shared and overlapping string payload ranges, including the empty-string encoding whose value field is disregarded.
- Test placement: extend the existing `lexer/lexer_test.go`; do not add a test file.
- Production changes: only if tests expose a decoder defect.
- Acceptance criteria:
  - [ ] Two strings may reference the same exact character-data range.
  - [ ] Two strings may reference partially overlapping character-data ranges.
  - [ ] Empty strings ignore their encoded value/offset field and do not create a false record-region boundary.
  - [ ] Verify decoded values, object count, sequence size, and following token alignment across all four BOS encodings.
  - [ ] Record local test and CI results honestly; unavailable CI must not block subsequent increments.
