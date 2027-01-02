# Increment 1288 — correct Parser illegal-token test fixtures

Date: 2026-12-20
Branch: `main`

## Evidence
The captured CI #3430 Parser failures include two tests that do not construct the token they claim to test:
- `TestCompositeDiagnosticsTrackMixedNewlineSourcePositions` scans for `lexer.ArrayEnd` while calling it an illegal token, and its source contains `@`. In PostScript, `@` is a valid name character; the lexer correctly returns a Name token rather than `lexer.Illegal`.
- `TestParseDiscardsPartialProgramAfterCompositePrefixFailure` appends byte `0x01` and expects `lexer.Illegal`, but the lexer treats ordinary non-delimiter bytes as a name token. `Lexer.All` returns tokens plus EOF; lexical errors are returned as `LexError`, not materialized as `lexer.Illegal`.
- These are test-fixture defects, not evidence of a production parser bug. Parser APIs accept explicit token slices, so parser handling of a synthetic `lexer.Illegal` token should be tested by constructing that token at the position where the marker appears.

## Tasks
- [x] Archive this plan before edits.
- [x] Added `tokensWithIllegalMarker` in existing `parser/parser_test.go`; it lexes the valid prefix and replaces EOF with a synthetic Illegal token at EOF's position, followed by EOF.
- [x] Rewrote mixed-newline diagnostics test to use the helper; it now asserts the actual Illegal token position and parser error position.
- [x] Rewrote partial-program rollback test to use the helper; the marker is not passed to the lexer as ordinary source.
- [x] Kept all Parser tests in `parser/parser_test.go`; no new test file.
- [x] Corrected the remaining dictionary mixed-newline expected position to the actual lexer-derived offset/line/column.
- [ ] Wait for CI validation; do not claim tests pass without a new run.

## Validation
- Evidence comes from CI #3430 run `50572763541`, job `156048273397`, source `c417ec5`.
- The old CI also reported many unrelated Parser BOS materialization and VM failures. This increment does not modify production code or those tests.
- CI #3437 run `50573980172` remains queued at plan creation; it validates the prior Lexer changes.
- No local Go test execution is available.

## Acceptance
- The fixtures contain a real `lexer.Illegal` token after a valid composite prefix.
- Positions are derived from the lexer EOF position at the marker, preserving mixed CRLF/LF accounting.
- No test-only expectation changes are made to production behavior.


## Implementation checkpoint
- [x] Helper and both fixture corrections committed in `4700ddf` and `1b7b560`.
- [ ] CI validation pending. Run `50574243385` was cancelled after the next source/test commit; inspect the new run for the latest test commit.
- No local Go tests were run; validation remains incomplete.
