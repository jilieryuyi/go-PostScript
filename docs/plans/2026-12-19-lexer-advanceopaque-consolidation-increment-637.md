# Increment 637 — consolidate opaque scanner advancement

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: resolve duplicate `(*Lexer).advanceOpaque` method declarations found in `lexer/lexer.go` and `lexer/binary.go`.
- Production change: retain the boundary-aware implementation in `lexer/binary.go`, remove the duplicate implementation from `lexer/lexer.go`, and keep `advanceN` delegating to the single implementation.
- Test placement: reuse Increment 636's CRLF boundary tests in `lexer/lexer_test.go`; no new test file.
- Acceptance criteria:
  - [ ] Confirm exactly one `(*Lexer).advanceOpaque` declaration remains in the Lexer package.
  - [ ] Preserve the boundary-aware CRLF behavior and opaque byte-count clamping.
  - [ ] Keep `advanceN` behavior unchanged through delegation.
  - [ ] Run gofmt, focused Lexer tests, and full Go suite when a Go runner is available; report unexecuted checks honestly.
  - [ ] Archive code, test, CI, and validation status in the incremental plan, development plan, status, and log.
