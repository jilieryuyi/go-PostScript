# Increment 238 — BOS inline payload metadata through ParseSource

## Completed
- [x] Reviewed existing direct Parser UTF-8 byte-length tests and Lexer BOS inline payload decoding; this increment adds the missing public source-to-AST integration case.
- [x] Added `TestParseSourceBOSInlineUTF8PayloadMetadata` to `parser/parser_test.go`.
- [x] Fixture includes an executable Type 3 inline UTF-8 name (`é`, 2 bytes) and a literal Type 5 inline UTF-8 string (`🙂`, 4 bytes), with explicit payload offsets and byte lengths.
- [x] Asserted resulting AST node/token kinds, exact UTF-8 values, and executable/literal semantics.
- [x] No production changes and no additional test files.

## Validation
- [ ] Local gofmt, focused/full tests, Race / Vet, and coverage were not executed; no pass is claimed.
- [ ] CI status for the latest documentation commit remains to be checked.

## Status
Implementation and documentation complete; runtime validation remains pending.
