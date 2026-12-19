# Increment 631 — BOS character-data interval boundaries

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: characterize shared, adjacent, overlapping, and nested Name/String payload intervals and exact object-record/data-region boundaries.
- Test placement: append cases to `lexer/lexer_test.go`; no additional test file.
- Production changes: only for reproducible decoder defects demonstrated by the new tests.
- Acceptance criteria:
  - [ ] Verify distinct Name/String objects may share identical payload bytes.
  - [ ] Verify adjacent, overlapping, and contained character-data ranges.
  - [ ] Verify the object-record region boundary is derived from the earliest non-empty Name/String payload offset.
  - [ ] Verify unaligned, partial-record, and record-overlap boundaries are rejected.
  - [ ] Verify empty Name/String values disregard their offsets according to the format rules.
  - [ ] Record local/CI validation honestly; CI failure or absence must not block further development.
