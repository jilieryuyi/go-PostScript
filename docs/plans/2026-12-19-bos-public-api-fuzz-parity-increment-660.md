# Increment 660 — BOS public API fuzz parity

- Date: 2026-12-19
- Branch: `main`
- Status: Planned; implementation pending
- Module: `lexer`
- Scope: fuzz arbitrary bounded byte streams through the public `All()` and repeated `Next()` APIs, concentrating on BOS headers, payloads, truncation, and trailing PostScript tokens.
- Test placement: extend `lexer/lexer_test.go`; do not add another test file.
- Production changes: only for a reproducible behavioral inconsistency or decoder defect.
- Acceptance criteria:
  - [ ] Add deterministic seeds for empty input, truncated BOS headers, valid normal/extended BOS, malformed object records, and BOS followed by ordinary tokens.
  - [ ] Bound fuzz input length before constructing lexers.
  - [ ] Assert successful `All()` results equal the complete repeated-`Next()` token stream, including EOF.
  - [ ] For failures, assert both public APIs report the same lexical error position and message.
  - [ ] Exercise all four BOS byte-order/native-real token variants through seed cases.
  - [ ] Keep tests consolidated in `lexer/lexer_test.go`.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record actual formatting, focused tests, full tests, fuzz, and coverage status without claiming unrun checks.
- CI policy: runner or CI failures do not block independent development.
