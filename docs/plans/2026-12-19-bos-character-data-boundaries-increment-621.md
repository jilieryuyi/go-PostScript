# Increment 621 — BOS character-data boundary semantics

- Date: 2026-12-19
- Branch: main
- Status: Implemented; CI failed without available job diagnostics; local validation unavailable
- Module: lexer
- Scope: strengthen Name/String character-data offset boundary coverage across all BOS byte-order and real-format token variants.
- Test placement: extend lexer/lexer_test.go; no new test file.
- Production changes: only if tests reveal an implementation defect.
- Acceptance criteria:
  - [x] Cover overlapping but in-bounds Name and String ranges over shared character data.
  - [x] Cover a non-empty String range ending exactly at payload end.
  - [x] Exercise all four BOS token encodings (big/little endian, standard/native-real).
  - [x] Assert Name=`foo`, String=`oo`, BOS metadata, and BOS followed by EOF.
  - [x] Added coverage to existing lexer/lexer_test.go; no production changes or additional test files.
