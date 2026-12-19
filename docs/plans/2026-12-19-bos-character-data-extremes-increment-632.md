# Increment 632 — BOS character-data offset and length extremes

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: exercise 16-bit Name/String lengths and 32-bit offsets at boundary values, including arithmetic-overflow-shaped inputs and header-size variants.
- Test placement: append to `lexer/lexer_test.go`; do not create a separate test file.
- Production changes: only when a test demonstrates a concrete decoding defect.
- Acceptance criteria:
  - [ ] Verify maximum representable Name/String lengths are rejected safely when payload is insufficient.
  - [ ] Verify maximum 32-bit offsets and offset-plus-length combinations cannot wrap into valid ranges.
  - [ ] Verify valid final-byte and exact-end ranges.
  - [ ] Verify ordinary and extended BOS headers preserve equivalent boundary behavior.
  - [ ] Record CI and local validation accurately; CI availability must not block progress.
