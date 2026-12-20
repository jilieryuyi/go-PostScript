# Increment 1470 — Nested numeric-lookalike names through public ParseSource

Status: COMPLETE

## Goal
Verify that malformed numeric-looking spellings remain executable PostScript names when nested in arrays, procedures, and dictionary values, while valid numbers and literal names retain their distinct AST classifications.

## Audit
- Increment 1466 covers numeric-lookalike spellings at the top level through ParseSource.
- Existing nested numeric integration covers valid numbers in arrays/procedures/dictionaries, but not malformed numeric-lookalike names in those contexts.
- Keep the test suite consolidated in parser/parser_test.go; do not add a test file.

## Implementation
- [x] Added a focused public ParseSource integration test with array, procedure, and dictionary contexts.
- [x] Covered malformed lookalikes `23A`, `1e+`, `1.2.3`, and `16#gg` across the three composite forms.
- [x] Asserted each lookalike is an executable `lexer.Name` AtomNode with its exact string value and original spelling.
- [x] Asserted neighboring valid numeric atoms and literal-name dictionary keys retain their token kinds, values, and non-executable semantics.
- [x] Asserted exact source byte/line/column spans and source slices, including a CRLF comment prefix.
- [x] Extend an existing parser fuzz seed only if it adds distinct value without duplicating the deterministic matrix.
- [x] Keep all tests in parser/parser_test.go; no new test files.

## Validation
- [x] gofmt check.
- [x] go test ./...
- [x] Lexer and Parser statement coverage gates remain at 100%.
- [x] Race Detector.
- [x] All configured Fuzz targets.
- [x] go vet ./....
- [x] Diagnostics upload and runner cleanup complete.
- [x] Record final tested source SHA and CI run; mark this increment complete only after the full workflow succeeds.

## Notes
- Development branch: main.
- CI failures must be investigated and corrected; canceled runs are not treated as source failures.
- CI 100% statement coverage is not a claim of complete PLRM grammar conformance.


## Final validation — COMPLETE
- [x] Tested source commit: `32fa992a91f00a206b2b54cdc531b9f7eb96a0c5`.
- [x] CI #3696 (`50650120093`) completed with conclusion `success`.
- [x] All steps passed: gofmt, `go test ./...`, Lexer/Parser 100.0% statement coverage gates, Race Detector, all three Fuzz targets, `go vet ./...`, diagnostics upload, runner cleanup, and job completion.
- [x] Initial CI #3695 found one formatting-only extra blank line; corrected in source commit `32fa992a91f00a206b2b54cdc531b9f7eb96a0c5`, then fully revalidated.
