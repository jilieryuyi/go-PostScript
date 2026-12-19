# Increment 645 — BOS semantic-error cursor recovery

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; no CI run/status available; local runtime tests not executed
- Module: `lexer`
- Scope: verify scanner cursor behavior when a BOS header is complete but semantic object-record decoding fails, for normal and extended headers across all four BOS encodings.
- Test placement: extend `lexer/lexer_test.go`; no new test file.
- Production changes: only if a concrete cursor/recovery defect is exposed.
- Acceptance criteria:
  - [x] Cover normal and extended BOS headers for token types 128–131 (8 combinations).
  - [x] Assert semantic error context and token-start Position.
  - [x] Assert cursor stops immediately after the complete 4-/8-byte header and does not consume payload bytes.
  - [x] Call Next again and prove Integer and Name tokens plus EOF can be recovered from the untouched payload.
  - [ ] Local gofmt, focused Lexer tests, and full suite were not executed; no pass is claimed.
  - [x] Archive implementation and current CI evidence in plan, development plan, status, and log.

- Test commit: `7499cd585923ebcbcbdae1fa36283e765d64afbc`.
- CI lookup returned no push workflow runs or status checks.
