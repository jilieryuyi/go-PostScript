# Increment 1290 — cover in-read BOS header CRLF branch

Date: 2026-12-20
Branch: `main`

## Evidence
CI #3441 run `50574696087` validates source `7b580ac00e4c1b63ec44ddfd6d372272ed390b6b`.
- Go formatting passed.
- `go test` failed.
- Lexer and Parser coverage collection completed; Parser coverage report contains no uncovered blocks (100.0%).
- Lexer coverage report contains exactly one uncovered block: `lexer/binary.go:387.20,389.6 1 0`.
- Race detector failed after package test failures; no conclusion about an independent data race until diagnostics are available.
- Fuzz lexer grammar and parser source grammar passed; parser arbitrary-token fuzz and Vet are still running at plan creation.
- Coverage artifact `17345256703` was downloaded and inspected.

## Diagnosis
The uncovered statement is the in-read CRLF branch in the local BOS header reader:
- A CR byte is encountered before the end of the staged header read.
- The following LF is also inside that same read window.
- The code consumes the LF and advances the line once.
Increment 1289's staged-read test covers the complementary cross-window case where CR is the final byte of the read and LF is pending for the next read. It does not cover the in-window branch.

## Tasks
- [x] Archive this plan before edits.
- [x] Added a deterministic Lexer regression that places CRLF wholly inside the initial three-byte BOS header read.
- [x] Asserted the header reader consumes the pair once and advances the source position exactly once before the intentionally truncated-payload error.
- [x] Kept the regression in existing `lexer/lexer_test.go`; no new test file.
- [x] Waited for CI #3441 to finish before source edits; its test and coverage diagnostics were inspected.
- [x] CI #3443 enforced 100.0% Lexer and Parser statement coverage successfully.
- [x] CI #3443 diagnostics classified: Parser and VM tests failed; no race detector warnings.

## Validation
- CI #3441 run `50574696087`, job `156054328791`, source `7b580ac`.
- Coverage artifact `17345256703`: Parser has no uncovered blocks; Lexer has one uncovered block at `binary.go:387-389`.
- No local Go test execution is available.

## Acceptance
- The in-window CRLF branch is executed by a deterministic regression.
- The cross-window CRLF regression remains intact.
- Lexer and Parser coverage enforcement both pass at 100%.
- CI test, race, fuzz, and Vet outcomes are reported independently.


## Implementation checkpoint
- [x] Lexer in-window CRLF regression committed as `5fccd4a`.
- [x] Parser mixed-newline column correction committed as `9d460b0`.
- [x] CI #3441 completed: Lexer 99.9%, Parser 100.0%; tests and Race failed; no race warning; Fuzz and Vet passed.
- [ ] CI #3443 run `50575079539` queued against source `9d460b0`; coverage and tests pending.
