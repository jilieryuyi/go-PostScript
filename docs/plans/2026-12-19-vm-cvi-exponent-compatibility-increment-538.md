# Increment 538 — preserve exponent-form cvi strings

## Goal
Correct an edge-case regression in increment 537: exact decimal conversion must continue accepting exponent-form numeric strings that the previous cvi conversion path accepted.

## Inspection finding
- `parseDecimalInteger` validates exponent syntax but delegates to `big.Rat.SetString`, which does not parse decimal exponent notation such as `1e3`.
- This creates an inconsistent state: the syntax validator accepts the token, but the exact parser rejects it.
- Implement decimal/exponent parsing directly with integer arithmetic; truncate toward zero and enforce int64 bounds without float64.

## Checklist
- [x] Parse sign, integer digits, fractional digits, and optional exponent exactly.
- [x] Bound exponent handling to avoid unbounded allocation; preserve mathematically correct overflow/zero outcomes.
- [x] Add positive/negative exponent and fractional exponent tests to the existing cvi conversion test group in `vm/vm_test.go`.
- [x] Add invalid exponent and overflow preservation tests.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...` only when executable environment is available; do not claim unrun tests passed.
- [x] Record current CI run IDs and observed states; append final outcomes when completed. CI failures do not block next work.

## Implementation record
- Replaced the rational-string fallback with exact decimal digit/exponent processing and integer parsing; no float64 intermediate is used.
- Supports optional sign, fractional digits, and e/E exponent notation.
- Truncates toward zero by dropping decimal digits; handles very large exponents without unbounded power allocation.
- Zero with an oversized exponent remains zero.
- Added grouped positive/negative exponent, fractional exponent, zero exponent, overflow, and malformed exponent cases in `vm/vm_test.go`.
- Local gofmt and Go tests have not been executed through this GitHub connection; no pass is claimed.
- Go CI Run `50420890987` and Runner Diagnostic Run `50420890967` are queued for test commit `dec4f4c`; no result is available yet. A preceding Go CI Run `50420873778` was cancelled after a newer commit superseded it. Increment 537 Go CI Run `50420702667` completed as failure with `steps=[]`, exposing no Go test output or root cause.

## Validation policy
Only actually executed checks may be marked passed. Keep all VM operator tests in the existing VM test file.
