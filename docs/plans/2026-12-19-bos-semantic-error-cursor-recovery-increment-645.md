# Increment 645 — BOS semantic-error cursor recovery

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: verify scanner cursor behavior when a BOS header is complete but semantic object-record decoding fails, for normal and extended headers across all four BOS encodings.
- Test placement: extend `lexer/lexer_test.go`; no new test file.
- Production changes: only if a concrete cursor/recovery defect is exposed.
- Acceptance criteria:
  - [ ] Cover normal and extended BOS headers for token types 128–131.
  - [ ] Assert semantic error context and token-start Position.
  - [ ] Assert cursor stops immediately after the complete 4-/8-byte header and does not consume payload bytes.
  - [ ] Call Next again and prove ordinary tokens can be recovered from the untouched payload.
  - [ ] Run gofmt, focused Lexer tests, and full suite when a Go runner is available; report unexecuted checks honestly.
  - [ ] Archive completion in plan, development plan, status, and log.
