# Increment 90 — VM integer division and remainder

Date: 2026-12-18
Branch: main

## Goal
Complete the next core arithmetic slice with integer quotient and remainder operators, using truncation-toward-zero semantics and preserving the operand stack on all validation failures.

| ID | Work | Acceptance | Status |
|---|---|---|---|
| P90-01 | Register `idiv` and `mod` | Both resolve from standard registry and systemdict | Planned |
| P90-02 | Implement integer-only quotient and remainder | Quotient truncates toward zero; remainder follows dividend sign | Planned |
| P90-03 | Guard divide-by-zero and MinInt64 / -1 overflow | Errors leave both operands unchanged | Planned |
| P90-04 | Add tests to existing `vm/vm_test.go` | Positive/negative operands, exact division, boundaries, malformed payload and stack effects | Planned |
| P90-05 | Update operator matrix, plan, status and log | Implementation status is not confused with conformance | Planned |
| P90-06 | Run gofmt, `go test ./...`, race, vet and fuzz | Record only actual execution results | Pending |
| P90-07 | Check Go CI and Runner Diagnostic | Runner-start failures are infrastructure diagnostics, not test outcomes | Pending |
| P90-08 | Revisit Lexer / Parser coverage | Independent real profiles each show 100.0% statements | Pending |

## Semantics
- `idiv` accepts two Integer objects and computes a quotient truncated toward zero.
- `mod` accepts two Integer objects and returns the signed remainder, consistent with Go's truncation-toward-zero quotient convention.
- A zero divisor is rejected without consuming operands.
- `MinInt64 / -1` is rejected by `idiv` because the quotient cannot be represented in the VM's signed 64-bit integer model. `mod` for the same pair is zero.
- Non-integer operands and malformed integer payloads are rejected atomically.
