# Increment 636 — BOS payload CRLF boundary accounting

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: verify line/column accounting when an opaque BOS payload contains CRLF or ends immediately after CR and the following source byte is LF.
- Test placement: extend the existing `lexer/lexer_test.go`; do not create a new test file.
- Production changes: only if a test exposes a concrete cursor-accounting defect.
- Acceptance criteria:
  - [ ] Exercise all four BOS encodings (big/little endian and native-real variants).
  - [ ] Verify CRLF split across the BOS payload boundary is counted as one line ending.
  - [ ] Verify CRLF fully inside the opaque payload is counted as one line ending.
  - [ ] Assert BOS token end positions, following integer token positions, and stable EOF positions.
  - [ ] Run gofmt, focused Lexer tests, full Go tests, and independent coverage when a Go runner is available; report unavailable execution honestly.
  - [ ] Archive the result in development plan, status, log, and coverage notes.
