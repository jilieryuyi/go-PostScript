# Increment 638 — extended BOS header CRLF boundary accounting

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; Go CI queued; local test execution remains unavailable
- Module: `lexer`
- Scope: complement Increment 636 by verifying CRLF line accounting with the eight-byte extended BOS header.
- Test placement: extend `lexer/lexer_test.go`; no new test file.
- Production changes: only if the new tests expose a concrete cursor defect.
- Acceptance criteria:
  - [x] Exercise extended BOS headers for all four encodings.
  - [x] Verify CRLF split between the extended BOS payload and following source bytes is counted once.
  - [x] Verify CRLF fully inside extended BOS payload data is counted once.
  - [x] Assert exact BOS, following integer, and EOF positions.
  - [ ] Local gofmt, focused Lexer tests, and full Go suite were not executed; no pass is claimed.
  - [x] Archive result in plan, development plan, status, and log.

- Test commit: `0494ec3b964d449288aedcacd8abd1879ba386be`.
- Go CI run `50439542689` completed with failure; job `155632236303` reports `steps=null` and no logs, so no test-level failure cause is available. CI failure does not block subsequent increments.
