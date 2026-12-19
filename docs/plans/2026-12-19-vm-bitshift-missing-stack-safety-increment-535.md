# Increment 535 — bitshift missing-stack safety

## Goal
Bring the `bitshift` VM operator's defensive entry contract in line with the other numeric operators. A missing execution context or operand stack must return an error rather than panic; insufficient operands must preserve the available operand.

## Inspection findings
- `OperatorRegistry.Execute` rejects a nil context, but a non-nil `ExecutionContext` may still have a nil `OperandStack`.
- `operatorBitshift` dereferences `c.OperandStack` without checking either receiver or stack.
- Existing tests cover normal shifts, extreme shift counts, wrong operand types, and malformed integer payloads, but not a missing stack.
- Tests belong beside the existing bitshift tests in `vm/vm_test.go`; no new test file is needed.

## Checklist
- [x] Add a defensive nil-context / nil-operand-stack guard to `operatorBitshift`.
- [x] Add colocated regression cases for nil context, nil operand stack, and insufficient operands.
- [x] Assert insufficient-operand failure leaves the available operand unchanged.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...` if an execution environment is available; never claim unrun tests passed.
- [x] Record CI run IDs and actual outcomes; CI failures do not block the next independent increment.
- [ ] Update `DEVELOPMENT_PLAN.md` and `DEVELOPMENT_STATUS.md`.

## Implementation and validation
- Added a nil-context / nil-operand-stack guard to `operatorBitshift`.
- Added regression coverage next to existing bitshift tests in `vm/vm_test.go`; covers nil context, missing stack, and one-operand failure atomicity.
- No new test file and no unrelated production changes.
- Local gofmt and Go test commands have not been executed through this GitHub connection; no pass is claimed.
- CI will be checked after the implementation commits.

## Validation policy
Only commands actually executed may be marked passed. Distinguish source/test additions from executed validation and report CI runner failures without attributing an unverified root cause.

- Go CI Run `50420232699` and Runner Diagnostic Run `50420232658` both failed. Their jobs reported empty `steps` arrays, runner ID 0, and no runner name; no test output was exposed, so the cause is unknown.
