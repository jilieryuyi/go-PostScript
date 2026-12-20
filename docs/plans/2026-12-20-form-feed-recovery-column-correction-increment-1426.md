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
- [ ] 1426.3 Correct the existing table row in `lexer/lexer_test.go` to expect token span column 5..7; keep EOF derived from the corrected end position.
- [ ] 1426.4 Update Increment 1425/1426 plan, status and development log with CI evidence and the correction.
- [ ] 1426.5 Trigger replacement CI and verify standard tests, Race, coverage, Fuzz and Vet; repair any further evidence-backed failures.

## Acceptance
- Only the incorrect expected positions change; lexer production behavior is unchanged.
- The test remains in the existing `lexer/lexer_test.go`; no new test file.
- Replacement CI passes gofmt, `go test ./...`, 100% Lexer/Parser statement coverage, Race, all configured Fuzz targets, and Vet.

## Validation
CI #3604: gofmt passed; Lexer and Parser coverage each measured 100.0% and the gate passed; Lexer Fuzz, Parser source Fuzz, Parser arbitrary-token-stream Fuzz, and Vet passed. Standard tests and Race failed only at the Form Feed case described above. No full green CI result is claimed.
