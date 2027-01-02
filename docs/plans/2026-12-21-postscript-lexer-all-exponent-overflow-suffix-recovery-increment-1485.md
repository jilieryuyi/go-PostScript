# Increment 1485 — Lexer.All() decimal exponent overflow suffix recovery

## Goal
Verify that a decimal exponent overflow is reported at the offending numeric token without consuming or corrupting the following source. This complements Increment 1483, which proves aggregate-error atomicity and parity with incremental Next() when the overflowing token ends the input.

## Evidence and scope
- `Lexer.Next()` scans a complete word before returning the numeric-range `LexError`; the cursor should therefore be at the end of that word.
- `Lexer.All()` returns a nil token slice on any lexical error, while the same Lexer remains usable for subsequent `Next()` calls.
- Existing tests cover overflow at input start and after valid prefixes, but the fixtures end at the overflowing token; suffix preservation after the error is not pinned down.

## Implementation
- [x] Extend the existing consolidated test in `lexer/lexer_test.go` (or add one adjacent test in that same file) with overflow tokens followed by a name, literal name, or structural delimiter.
- [x] Include a case after a valid prefix and a CRLF-separated case.
- [x] Assert `All()` returns nil tokens and a `*LexError` at the exact numeric token start.
- [x] Assert the cursor stops at the overflow token end, not at the end of the source.
- [x] Resume with `Next()` and assert the suffix token(s), exact values/kinds, and source positions are preserved.
- [x] Compare the error and recovery behavior with an independently advanced Lexer using `Next()`.
- [x] Keep all Lexer tests in `lexer/lexer_test.go`; do not add a new test file. No production change unless a reproducible defect is found.

## Validation
- [x] Run gofmt.
- [x] Run `go test ./...`.
- [x] Enforce 100% Lexer and Parser statement coverage.
- [x] Run Race Detector, all configured Fuzz targets, and `go vet ./...`.
- [x] Inspect the complete hosted Go CI run for the exact source SHA; mark complete only when every required step and the workflow conclusion succeed.

## Constraints
- Work directly on `main`.
- Keep tests for the same module together.
- Preserve existing numeric token classification, error message, and source-position semantics.
- Do not push a new source commit while a required CI run is still active; the workflow uses cancel-in-progress.


## Completion
- Added `TestLexAllDecimalExponentOverflowPreservesFollowingTokens` to `lexer/lexer_test.go`.
- Covered overflow before a regular name, after an integer prefix before a literal name, and after CRLF before a Boolean token.
- Verified nil partial All() result, exact LexError position, cursor at overflow-token end, and successful suffix/EOF recovery from both All() and incremental Next() scanners.
- CI #3727 (run `50658404325`) passed every workflow step on source SHA `60ac637c14f41b56029738e602470615b9bbd3aa`: gofmt, full tests, both 100% coverage gates, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup.
- No production changes or new test files.
