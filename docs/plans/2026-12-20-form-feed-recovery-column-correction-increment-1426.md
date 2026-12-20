# Increment 1426 — Correct Form Feed recovery column expectation

Date: 2026-12-20
Branch: `main`

## Goal
Correct the one failing recovery assertion identified by CI #3604, preserving the lexer implementation and the grouped regression test.

## Findings
- CI #3604 (run 50610455201) passed gofmt, both package coverage runs and the 100% coverage gate, all three configured fuzz targets, and `go vet ./...`.
- `go test ./...` and `go test -race ./...` failed only on `TestLexErrorRecoveryAcrossCommentsAndMixedLineEndings/comment-lf-form-feed`.
- Actual token positions were start offset 8 / line 2 / column 5 and end offset 10 / line 2 / column 7. The test expected columns 6 and 8.
- Source `% c\n\f<4G42`: LF starts line 2 at column 1; Form Feed is whitespace but not a line break and advances the column once; the malformed `<4G` consumes three columns. Thus the following `42` starts at column 5. The lexer behavior is correct; only the expected coordinates are off by one.

## Plan
- [x] 1426.1 Inspect completed CI #3604 job logs and isolate the exact failing test and assertions.
- [x] 1426.2 Trace byte offsets and line/column updates through `skipSpaceAndComments`, `advance`, and malformed hex recovery.
- [x] 1426.3 Correct the existing table row in `lexer/lexer_test.go` to expect token span column 5..7; keep EOF derived from the corrected end position.
- [x] 1426.4 Update Increment 1425/1426 plan, status and development log with CI evidence and the correction.
- [x] 1426.5 Replacement CI #3605 (run 50610800931) passed all required checks: gofmt, `go test ./...`, Lexer/Parser 100% statement coverage, Race, Lexer Fuzz, Parser source Fuzz, arbitrary-token-stream Fuzz and Vet.

## Acceptance
- Only the incorrect expected positions change; lexer production behavior is unchanged.
- The test remains in the existing `lexer/lexer_test.go`; no new test file.
- Replacement CI passes gofmt, `go test ./...`, 100% Lexer/Parser statement coverage, Race, all configured Fuzz targets, and Vet.

## Validation
CI #3605 (run 50610800931) completed successfully for source SHA `615f51702bb4a876f8722ddc2bb06a9b69fafa38`: gofmt, `go test ./...`, Lexer/Parser 100.0% statement coverage and gate, Race, all three configured Fuzz targets, and `go vet ./...` passed.
