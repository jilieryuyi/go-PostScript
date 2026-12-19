# Increment 537 — exact decimal string conversion for cvi

## Goal
Prevent float64 rounding from rejecting valid decimal strings near the signed int64 boundaries during PostScript `cvi`.

## Inspection finding
- `operatorCvi` first tries exact base-10 integer parsing, then falls back to `parseNumericText` (float64) for decimal strings.
- Float64 cannot distinguish many decimal values near 2^63. For example, the valid decimal `9223372036854775807.0` rounds to 2^63 and is incorrectly rejected before truncation.
- Parse decimal strings as exact rationals, truncate toward zero, then validate the truncated integer against int64 bounds.

## Checklist
- [ ] Add exact decimal-string-to-int64 truncation helper using math/big.
- [ ] Preserve existing integer-string fast path and real-object conversion behavior.
- [ ] Add boundary tests for fractional strings near MaxInt64 and MinInt64, plus out-of-range values.
- [ ] Assert rejected conversions preserve the original operand.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...` when an execution environment is available; never claim unrun tests passed.
- [ ] Record CI run IDs and actual outcomes. CI failures do not block independent work.

## Validation policy
Only commands actually executed may be marked passed. Keep tests grouped in `vm/vm_test.go`; do not create a separate test file for this operator.
