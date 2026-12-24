# Increment 3562 — Top-level decimal-digit dispatch expectation fix

## Failure
User-reported full-suite run failed ten subtests in TestLexTopLevelByteDispatchExhaustive, for bytes 0x30–0x39.

## Root cause
The test's default branch assumed every non-delimiter, non-whitespace byte was a one-byte executable Name. That assumption is false for decimal digits: scanWord calls parseNumber, so each single digit is an Integer token.

## Change
- Add an explicit '0' through '9' branch to the existing exhaustive test.
- Assert Integer kind, int64 value 0–9, and exact one-byte source spelling.
- Do not change production code; behavior was already correct.
- Keep the test in lexer/lexer_test.go; no new test file.

## Acceptance
- [x] Failure domain classified.
- [x] Lexer implementation semantics inspected.
- [x] Test oracle corrected.
- [x] Production code unchanged.
- [x] No new test file.
- [ ] User-reported go test ./... -count=1 -v -timeout 300s passes.
- [x] CI ignored.

## Status
FIX COMMITTED / LOCAL VALIDATION PENDING.

Commit: cc501cc06aac1b2bc1f118a45d249089922bf1ad.
