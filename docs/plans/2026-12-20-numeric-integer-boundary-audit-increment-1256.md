# Increment 1256 — Decimal integer overflow and numeric conversion boundary audit

Date: 2026-12-20
Branch: `main`

## Objective
Continue the Lexer/Parser numeric-boundary review after Increment 1255, focusing on decimal integer values around the signed 64-bit boundary, radix integers, float64 promotion, underflow/overflow behavior, and preservation of PostScript numeric token semantics.

## Audit scope
- `lexer.parseNumber`, `numericSyntax`, and `realSyntax`.
- Decimal integers at MinInt64/MaxInt64 and immediately outside those limits.
- Radix integer bit-pattern conversion and signed two's-complement interpretation.
- Decimal values that promote to float64, including precision loss, finite extrema, overflow to infinity, and underflow.
- Parser finite-real validation and source-position diagnostics.
- Existing consolidated Lexer and Parser tests; add no new test file unless an independently justified module boundary requires it.

## Ordered tasks
- [x] Archive this increment before any implementation changes.
- [ ] Inspect existing numeric conversion implementation and consolidated test coverage.
- [ ] Establish exact expected PostScript behavior for integer overflow and real conversion from project documentation/specification already used by the implementation.
- [ ] Add only missing boundary regressions to existing `lexer/lexer_test.go` and/or `parser/parser_test.go`.
- [ ] Change runtime behavior only when a reproducible semantic defect is established.
- [ ] Run gofmt, focused Lexer/Parser tests, `go test ./...`, coverage, race, fuzz, and `go vet ./...` in CI.
- [ ] Inspect the active Go CI run before pushing source changes; avoid cancelling the only in-flight validation run.
- [ ] Update root and docs development plan/status/log incrementally, recording commit IDs and exact validation outcomes.

## CI baseline
- Current main HEAD at audit start: `5f7c2aa2f8fbc12afccd22156a8169e58ab94ad9`.
- Go CI #3387 (run ID `50562947703`) is queued for source commit `aebaf01b7e94d40dcbede827738e40129925f37d`; it has not started and is not a pass.
- Recent runs #3385 and #3386 were cancelled; no successful validation is inferred from cancellation.
- Workflow concurrency cancels an in-progress run on a subsequent source push. Hold Lexer/Parser source changes until #3387 finishes or is explicitly superseded by a deliberate validation decision.

## Test organization
Keep all Lexer numeric regressions in `lexer/lexer_test.go` and Parser numeric regressions in `parser/parser_test.go`. Do not create one-file-per-case tests.

## Current status
Audit archived; implementation and test tasks pending. No test execution or coverage result is claimed.
