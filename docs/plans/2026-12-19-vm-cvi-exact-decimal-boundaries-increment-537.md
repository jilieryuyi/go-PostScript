# Increment 537 — exact decimal string conversion for cvi

## Goal
Prevent float64 rounding from rejecting valid decimal strings near the signed int64 boundaries during PostScript `cvi`.

## Inspection finding
- `operatorCvi` first tries exact base-10 integer parsing, then falls back to `parseNumericText` (float64) for decimal strings.
- Float64 cannot distinguish many decimal values near 2^63. For example, the valid decimal `9223372036854775807.0` rounds to 2^63 and is incorrectly rejected before truncation.
- Parse decimal strings as exact rationals, truncate toward zero, then validate the truncated integer against int64 bounds.

## Checklist
- [x] Add exact decimal-string-to-int64 truncation helper using math/big.
- [x] Preserve existing integer-string fast path and real-object conversion behavior.
- [x] Add boundary tests for fractional strings near MaxInt64 and MinInt64, plus out-of-range values.
- [x] Assert rejected conversions preserve the original operand.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...` when an execution environment is available; never claim unrun tests passed.
- [x] Record current CI run IDs and observed states; append final outcomes when runs complete. CI failures do not block independent work.

## Implementation record
- Added `parseDecimalInteger`, which validates decimal syntax and uses `big.Rat` / `big.Int` to truncate toward zero without float64 rounding.
- Kept the exact integer-string fast path and existing real-object conversion path.
- Added successful MaxInt64/MinInt64 fractional-boundary cases and rejected out-of-range decimal cases to the existing conversion test group.
- Added rejected-conversion stack-preservation coverage through the existing shared failure table.
- Local gofmt and Go tests have not been executed through this GitHub connection; no pass is claimed.
- Go CI Run `50420702667` and Runner Diagnostic Run `50420702742` are queued for code/test commit `6bd206a`; no test result is available yet. Increment 536's Go CI Run `50420417527` failed with an empty job-step list (`steps=[]`), so no Go test result or root cause was exposed.

## Validation policy
Only commands actually executed may be marked passed. Keep tests grouped in `vm/vm_test.go`; do not create a separate test file for this operator.
