# Increment 660 — BOS public API fuzz parity

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; execution pending
- Module: `lexer`
- Scope: fuzz arbitrary bounded byte streams through the public `All()` and repeated `Next()` APIs, concentrating on BOS headers, payloads, truncation, and trailing PostScript tokens.
- Test placement: extend `lexer/lexer_test.go`; do not add another test file.
- Production changes: only for a reproducible behavioral inconsistency or decoder defect.
- Acceptance criteria:
  - [x] Add deterministic seeds for empty input, truncated BOS headers, valid normal/extended BOS, malformed object records, and BOS followed by ordinary tokens.
  - [x] Bound fuzz input length before constructing lexers.
  - [x] Assert successful `All()` results equal the complete repeated-`Next()` token stream, including EOF.
  - [x] For failures, assert both public APIs report the same lexical error position and message.
  - [x] Exercise all four BOS byte-order/native-real token variants through seed cases.
  - [x] Keep tests consolidated in `lexer/lexer_test.go`.
  - [x] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record actual formatting, focused tests, full tests, fuzz, and coverage status without claiming unrun checks.
- CI policy: runner or CI failures do not block independent development.

- Implementation: `lexer/lexer_test.go`, `FuzzBOSPublicAPIsHaveConsistentResults`.
- The target bounds each input to 512 bytes and compares token streams or `LexError` position/message between `All()` and repeated `Next()`.
- Test commit: `a52d58da48add926bd99051a325d4811ee1bc80d`.
- GitHub Actions lookup currently returns no push workflow runs for the test commit.
- Local gofmt, focused/full Go tests, active fuzzing, and coverage have not been executed; no pass is claimed.
