# Increment 655 — BOS character-data error parity and recovery cursor

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; Go tests not executed
- Module: `lexer`
- Scope: verify malformed non-empty name/string ranges produce stable diagnostics and preserve the lexer cursor identically for normal and extended BOS headers.
- Test placement: add one table-driven test to the existing `lexer/lexer_test.go` BOS group.
- Production changes: only if a concrete defect is exposed.
- Acceptance criteria:
  - [x] Exercise BOS encodings 128–131.
  - [x] Exercise normal and extended headers with identical malformed name and string ranges.
  - [x] Assert stable error category/message and BOS-start error position.
  - [x] Assert failure leaves the cursor at the corresponding header boundary and does not consume payload bytes.
  - [x] Call `Next()` again and verify the next read begins at the preserved payload boundary.
  - [x] Compare the diagnostics across normal/extended header variants.
  - [x] Keep tests in `lexer/lexer_test.go`; no extra test files.
  - [ ] Local gofmt, focused Lexer tests, and full `go test ./...` were not executed through the GitHub connection; no pass is claimed.
  - [x] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- CI policy: CI failures do not block independent development increments.

- Implementation: lexer/lexer_test.go, TestLexBOSCharacterDataErrorsPreserveHeaderCursorAcrossVariants.
- Test commit: 2c18f858a89f72b4b3736a5bb1ccf99ee7a026dc.
- CI lookup for the test commit returned no workflow runs; no CI pass is claimed.
