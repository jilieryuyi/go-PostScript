# Increment 3533 — BOS array Length-field domain

Date: 2026-12-24

## Goal
Close the full unsigned 16-bit Length-field domain for non-empty and empty BOS array records.

## Scope
- Add `TestLexBinaryObjectSequenceArrayLengthDomainExhaustive` beside existing BOS array-reference tests in `lexer/lexer_test.go`.
- Exhaust all 65,536 Length values for each BOS token encoding 128–131.
- Verify Length 0 ignores the Value/offset field and yields an empty descriptor.
- Verify Length 1 accepts the sole subsidiary record at byte offset 8.
- Verify Length 2–65,535 are rejected because the referenced range extends beyond the two-record region.
- Check lexical error position and cursor rollback for invalid ranges.
- No production change and no new test file.

## Acceptance
- Static review confirms 4 × 65,536 field combinations and all three semantic regions (zero, exact-boundary valid, out-of-bounds).
- Local `go test ./... -count=1 -v -timeout 300s` validation is pending user feedback.
- CI results are ignored.

## Progress
- [x] Exhaustive test added to the existing lexer test file.
- [x] Committed on `main`.
- [ ] Await local full-suite validation.
