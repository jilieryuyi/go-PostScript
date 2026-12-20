# Increment 1399 — BOS All() recovery and repeatability

Date: 2026-12-20
Branch: `main`

## Goal
Verify that the convenience `Lexer.All()` API preserves the same documented cursor/recovery behavior as repeated `Next()` calls after a malformed BOS token, including normal and extended headers.

## Planned work
- [x] 1399.1 Add a focused regression test to the existing `lexer/lexer_test.go`; do not create a new test file.
- [x] 1399.2 Cover four BOS encodings and both header widths with a malformed BOS record followed by valid PostScript tokens.
- [x] 1399.3 Assert the first `All()` returns no partial token slice and the positioned `LexError`, while leaving the payload at the established recovery boundary.
- [x] 1399.4 Assert a subsequent `All()` resumes at the payload, returns the expected tokens and stable EOF; a further call remains at EOF.
- [x] 1399.5 Inspect remote CI trigger and record exact status; local Go execution is unavailable, so no test pass is claimed.
- [x] 1399.6 Archive the completed increment in `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.

## Scope
Test-only regression coverage. No production behavior change is planned unless the new test exposes a concrete defect.

## Implementation
Added `TestLexBOSAllRecoveryAfterDecodeErrorAcrossHeaders` to the existing lexer test file. It covers four encodings × normal/extended headers (8 cases), validates the first `All()` error and untouched payload cursor, resumes with Integer(42), Name("tail"), EOF, then checks repeated `All()` remains at EOF.

## Validation
The source change triggered CI run 50602144196 for commit `8d1a053dbfefab0470e71cab8febee89f807bfb1`; a follow-up formatting-only source commit was pushed as `fce6dc93ff06a8261cd721bf88f18bc9795ac796`, which may supersede/cancel that run. No local test execution was available; do not interpret queued CI as success.
