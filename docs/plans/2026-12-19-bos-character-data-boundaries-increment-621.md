# Increment 621 — BOS character-data boundary semantics

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: lexer
- Scope: strengthen Name/String character-data offset boundary coverage across all BOS byte-order and real-format token variants.
- Test placement: extend lexer/lexer_test.go; no new test file.
- Production changes: only if tests reveal an implementation defect.
- Acceptance criteria:
  - [ ] Cover overlapping but in-bounds Name and String ranges over shared character data.
  - [ ] Cover a non-empty character range ending exactly at payload end.
  - [ ] Exercise all four BOS token encodings (big/little endian, standard/native-real).
  - [ ] Assert decoded values and complete token consumption.
  - [ ] Record local validation and CI status accurately.
