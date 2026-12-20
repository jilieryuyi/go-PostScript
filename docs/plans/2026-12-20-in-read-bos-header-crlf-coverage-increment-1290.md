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
- [ ] Add a deterministic Lexer regression that places CRLF wholly inside the initial three-byte BOS header read.
- [ ] Assert the header reader consumes the pair once and advances the source position exactly once before the intentionally truncated-header/payload error.
- [ ] Keep the regression in existing `lexer/lexer_test.go`; no new test file.
- [ ] Wait for CI #3441 to finish before source edits, so its logs remain available and the run is not cancelled.
- [ ] Re-run CI and verify Lexer/Parser statement coverage at 100.0%.
- [ ] Separately classify remaining Parser/VM test failures and any actual race warnings.

## Validation
- CI #3441 run `50574696087`, job `156054328791`, source `7b580ac`.
- Coverage artifact `17345256703`: Parser has no uncovered blocks; Lexer has one uncovered block at `binary.go:387-389`.
- No local Go test execution is available.

## Acceptance
- The in-window CRLF branch is executed by a deterministic regression.
- The cross-window CRLF regression remains intact.
- Lexer and Parser coverage enforcement both pass at 100%.
- CI test, race, fuzz, and Vet outcomes are reported independently.
