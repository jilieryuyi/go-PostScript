# Increment 639 — extended BOS count and size endianness boundaries

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: strengthen extended BOS header boundary tests at the 8-bit/16-bit top-level-count transition and maximum uint16 count, across all four token encodings.
- Test placement: extend existing `TestLexBinaryObjectSequenceExtendedHeaderTopLevelCountBoundaries` in `lexer/lexer_test.go`; no new test file.
- Production changes: only if the expanded matrix reveals a concrete decoding defect.
- Acceptance criteria:
  - [ ] Cover top-level counts 1, 255, 256, and 65535.
  - [ ] Cover big/little endian and standard/native-real BOS token variants.
  - [ ] Assert decoded count, object count, first/last values, declared total size, BOS end offset, and EOF offset.
  - [ ] Keep fixture generation endian-aware for both the count and total-size fields.
  - [ ] Run gofmt, focused Lexer tests, and full Go suite when a Go runner is available; report unavailable execution honestly.
  - [ ] Archive result in plan, development plan, status, and log.
