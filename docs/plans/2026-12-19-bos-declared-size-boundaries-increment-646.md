# Increment 646 — BOS declared-size and token-boundary matrix

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; no CI run/status available; local runtime tests not executed
- Module: `lexer`
- Scope: exercise BOS declared total-size boundaries and ensure trailing PostScript bytes remain outside the binary object sequence.
- Test placement: extend `lexer/lexer_test.go`; no new test file.
- Production changes: only if tests expose a concrete scanner defect.
- Acceptance criteria:
  - [x] Cover all four BOS token encodings (128–131).
  - [x] Cover normal 4-byte and extended 8-byte headers.
  - [x] Verify declared total size includes exactly header plus object-record payload, not trailing source bytes.
  - [x] Verify the next token begins exactly at the declared sequence end and EOF follows at the source end.
  - [x] Cover exact minimum one-record sequence sizes and truncated declared payload boundaries.
  - [ ] Local gofmt, focused Lexer tests, and full suite were not executed; no pass is claimed.
  - [x] Archive implementation and current CI evidence in plan, development plan, status, and log.

- Test commit: `6d53d1291a5f24825778fb7993281791c727def6`.
- CI lookup returned no push workflow runs or status checks.
