# Increment 638 — extended BOS header CRLF boundary accounting

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: complement Increment 636 by verifying CRLF line accounting with the eight-byte extended BOS header.
- Test placement: extend `lexer/lexer_test.go`; no new test file.
- Production changes: only if the new tests expose a concrete cursor defect.
- Acceptance criteria:
  - [ ] Exercise extended BOS headers for all four encodings.
  - [ ] Verify CRLF split between the extended BOS payload and following source bytes is counted once.
  - [ ] Verify CRLF fully inside extended BOS payload data is counted once.
  - [ ] Assert exact BOS, following integer, and EOF positions.
  - [ ] Run gofmt, focused Lexer tests, and full Go suite when a Go runner is available; report unexecuted checks honestly.
  - [ ] Archive result in plan, development plan, status, and log.
