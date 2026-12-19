# Increment 538 — preserve exponent-form cvi strings

## Goal
Correct an edge-case regression in increment 537: exact decimal conversion must continue accepting exponent-form numeric strings that the previous cvi conversion path accepted.

## Inspection finding
- `parseDecimalInteger` validates exponent syntax but delegates to `big.Rat.SetString`, which does not parse decimal exponent notation such as `1e3`.
- This creates an inconsistent state: the syntax validator accepts the token, but the exact parser rejects it.
- Implement decimal/exponent parsing directly with integer arithmetic; truncate toward zero and enforce int64 bounds without float64.

## Checklist
- [ ] Parse sign, integer digits, fractional digits, and optional exponent exactly.
- [ ] Bound exponent handling to avoid unbounded allocation; preserve mathematically correct overflow/zero outcomes.
- [ ] Add positive/negative exponent and fractional exponent tests to the existing cvi conversion test group in `vm/vm_test.go`.
- [ ] Add invalid exponent and overflow preservation tests.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...` only when executable environment is available; do not claim unrun tests passed.
- [ ] Record CI run IDs and outcomes; CI failures do not block next work.

## Validation policy
Only actually executed checks may be marked passed. Keep all VM operator tests in the existing VM test file.
