# Increment 636 — BOS payload CRLF boundary accounting

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; tests committed; execution and coverage remain unverified
- Module: `lexer`
- Scope: verify line/column accounting when an opaque BOS payload contains CRLF or ends immediately after CR and the following source byte is LF.
- Test placement: extend the existing `lexer/lexer_test.go`; do not create a new test file.
- Production changes: only if a test exposes a concrete cursor-accounting defect.
- Acceptance criteria:
  - [x] Exercise all four BOS encodings (big/little endian and native-real variants).
  - [x] Verify CRLF split across the BOS payload boundary is counted as one line ending.
  - [x] Verify CRLF fully inside the opaque payload is counted as one line ending.
  - [x] Assert BOS token end positions, following integer token positions, and stable EOF positions.
  - [ ] Local gofmt, focused Lexer tests, full Go tests, and independent coverage were not executed; no test pass or coverage result is claimed.
  - [x] Archive the result in development plan, status, and log; parser coverage notes were not changed because this increment targets Lexer only.

- Test commit: `e907386998031ecda08352ce7be29309cd37e358`.
- CI lookup for the test commit returned no push workflow runs and no status checks; this does not block subsequent increments.
