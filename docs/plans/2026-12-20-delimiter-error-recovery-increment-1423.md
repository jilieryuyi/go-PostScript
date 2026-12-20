# Increment 1423 — Correct mixed-whitespace positions and delimiter-error recovery

Date: 2026-12-20
Branch: `main`

## Goal
Correct the Form Feed column expectation in Increment 1422 based on the current Lexer position model, then extend recovery coverage for unexpected closing delimiters and isolated greater-than signs when followed by valid tokens.

## Plan
- [x] 1423.1 Recheck main and hosted CI #3601.
- [x] 1423.2 Audit the Form Feed case against `advance()`: Form Feed is whitespace but not a line break, so it increments the column.
- [x] 1423.3 Correct the existing mixed-line-ending recovery expected positions.
- [x] 1423.4 Add table-driven recovery tests for unexpected `)` and isolated `>`, including exact following-token positions.
- [ ] 1423.5 Update plan/status/log and inspect hosted CI.

## Acceptance
- The Form Feed case expects the column after the Form Feed to advance, not reset.
- Unexpected delimiter errors retain the existing scanner behavior and the following token is asserted at its exact position.
- Tests stay in `lexer/lexer_test.go`; no new test file.
- No production code change unless a test demonstrates a genuine implementation defect.

## Validation
No local Go execution is available in this workflow. Formatting, focused/full tests, coverage, Race, Fuzz, Vet, and hosted CI remain pending until actually run. Queued CI is not a pass.
