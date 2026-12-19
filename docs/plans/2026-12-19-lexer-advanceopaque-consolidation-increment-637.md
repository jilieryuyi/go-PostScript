# Increment 637 — consolidate opaque scanner advancement

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static declaration audit passed; runtime tests and CI remain unavailable
- Module: `lexer`
- Scope: resolve duplicate `(*Lexer).advanceOpaque` method declarations found in `lexer/lexer.go` and `lexer/binary.go`.
- Production change: retain the boundary-aware implementation in `lexer/binary.go`, remove the duplicate implementation from `lexer/lexer.go`, and keep `advanceN` delegating to the single implementation.
- Test placement: reuse Increment 636's CRLF boundary tests in `lexer/lexer_test.go`; no new test file.
- Acceptance criteria:
  - [x] Confirmed exactly one `(*Lexer).advanceOpaque` declaration remains across `lexer/lexer.go` and `lexer/binary.go`.
  - [ ] Preserve the boundary-aware CRLF behavior and opaque byte-count clamping.
  - [ ] Keep `advanceN` behavior unchanged through delegation.
  - [ ] Local gofmt, focused Lexer tests, and full Go suite were not executed; no passing result is claimed.
  - [x] Archived code, test, CI, and validation status in the incremental plan, development plan, status, and log.

- Fix commit: `af061c07e69d1fa81c6769deb68e0f601bfcec9d`.
- Static audit: one method declaration remains; `advanceN` remains present and delegates to it.
- CI lookup for the fix commit returned no push workflow runs and no status checks; this does not block subsequent increments.
