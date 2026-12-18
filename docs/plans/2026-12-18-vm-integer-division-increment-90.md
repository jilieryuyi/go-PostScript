# Increment 90 — VM integer division and remainder

Date: 2026-12-18
Branch: main

## Goal
Complete the next core arithmetic slice with integer quotient and remainder operators, using truncation-toward-zero semantics and preserving the operand stack on all validation failures.

| ID | Work | Acceptance | Status |
|---|---|---|---|
| P90-01 | Register `idiv` and `mod` | Both resolve from standard registry and systemdict | Complete (code written) |
| P90-02 | Implement integer-only quotient and remainder | Quotient truncates toward zero; remainder follows dividend sign | Complete (code written) |
| P90-03 | Guard divide-by-zero and MinInt64 / -1 overflow | Errors leave both operands unchanged | Complete (code written) |
| P90-04 | Add tests to existing `vm/vm_test.go` | Positive/negative operands, exact division, boundaries, malformed payload and stack effects | Complete (written; execution pending) |
| P90-05 | Update operator matrix, plan, status and log | Implementation status is not confused with conformance | Complete |
| P90-06 | Run gofmt, `go test ./...`, race, vet and fuzz | Record only actual execution results | Pending |
| P90-07 | Check Go CI and Runner Diagnostic | Runner-start failures are infrastructure diagnostics, not test outcomes | Complete (checked; runner did not start) |
| P90-08 | Revisit Lexer / Parser coverage | Independent real profiles each show 100.0% statements | Pending |

## Semantics
- `idiv` accepts two Integer objects and computes a quotient truncated toward zero.
- `mod` accepts two Integer objects and returns the signed remainder, consistent with Go's truncation-toward-zero quotient convention.
- A zero divisor is rejected without consuming operands.
- `MinInt64 / -1` is rejected by `idiv` because the quotient cannot be represented in the VM's signed 64-bit integer model. `mod` for the same pair is zero.
- Non-integer operands and malformed integer payloads are rejected atomically.


## Implementation record
- `vm/operator.go`: registered and implemented `idiv` and `mod` with integer-only validation and atomic failure behavior.
- `vm/vm_test.go`: added positive/negative quotient and remainder, zero divisor, MinInt64 boundary, malformed payload, type rejection, and stack-preservation cases.
- Implementation commit `0a9b742`; test commit `e6418c3`.
- Runtime validation and CI diagnosis remain pending.


## CI diagnostic update
- Go CI `50276578171` and Runner Diagnostic `50276577993` were checked for test commit `e6418c3793ce0fed348153e0b5dc157c7db55002`.
- Both jobs concluded failure with `steps: null`; no validation step ran. Treat this as a runner/infrastructure failure only.
- P90-06 remains pending for real gofmt, `go test ./...`, race, vet and fuzz execution. P90-08 remains pending for independent Lexer / Parser coverprofiles at 100.0%.
