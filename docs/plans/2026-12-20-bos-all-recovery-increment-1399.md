# Increment 1399 — BOS All() recovery and repeatability

Date: 2026-12-20
Branch: `main`

## Goal
Verify that the convenience `Lexer.All()` API preserves the same documented cursor/recovery behavior as repeated `Next()` calls after a malformed BOS token, including normal and extended headers.

## Planned work
- [ ] 1399.1 Add a focused regression test to the existing `lexer/lexer_test.go`; do not create a new test file.
- [ ] 1399.2 Cover four BOS encodings and both header widths with a malformed BOS record followed by valid PostScript tokens.
- [ ] 1399.3 Assert the first `All()` returns no partial token slice and the positioned `LexError`, while leaving the payload at the established recovery boundary.
- [ ] 1399.4 Assert a subsequent `All()` resumes at the payload, returns the expected tokens and stable EOF; a further call remains at EOF.
- [ ] 1399.5 Run available validation and record exact results; do not claim local test success if execution is unavailable.
- [ ] 1399.6 Archive the completed increment in `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.

## Scope
Test-only regression coverage. No production behavior change is planned unless the new test exposes a concrete defect.
