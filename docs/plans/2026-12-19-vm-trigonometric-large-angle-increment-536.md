# Increment 536 — trigonometric degree reduction

## Goal
Avoid intermediate overflow in the VM's PostScript degree-based `sin` and `cos` operators for finite, very large real angles.

## Inspection findings
- `unaryNumericOperator` currently evaluates `math.Sin(n * math.Pi / 180)` and the corresponding cosine expression.
- A finite input near `math.MaxFloat64` overflows during multiplication by `math.Pi`, producing a non-finite result and an erroneous operator failure even though the trigonometric functions are defined for finite angles.
- Reduce the angle modulo 360 degrees before converting to radians. This keeps the intermediate bounded and preserves the degree-based operator contract.
- Existing unary numeric tests are grouped in `vm/vm_test.go`; extend that table/test region rather than adding another file.

## Checklist
- [x] Reduce finite degree inputs with `math.Remainder(n, 360)` before radians conversion for sin/cos.
- [x] Add large finite positive and negative angle regression cases for both operators.
- [x] Verify results against the reduced-angle reference and assert successful stack replacement.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...` when an execution environment is available; never claim unrun tests passed.
- [x] Record current CI run IDs and observed states; final outcomes will be appended when completed. CI failures do not block subsequent independent increments.

## Implementation record
- Updated the sin/cos branches to reduce degrees with `math.Remainder(n, 360)` before radians conversion.
- Added four extreme finite angle inputs (positive/negative `math.MaxFloat64` and `1e300`) for both operators in the existing VM test file.
- Test asserts finite expected output and normal operand-stack consumption.
- Local gofmt and Go test commands have not been executed through this GitHub connection; no pass is claimed.
- Go CI Run `50420417527` is in progress for test commit `659ec72`; Runner Diagnostic Run `50420417367` is queued. The earlier production-fix Go CI Run `50420406111` was cancelled when the test commit superseded it; diagnostic Run `50420406104` remains queued. No test result is available yet.

## Validation policy
Only commands actually executed may be marked passed. Distinguish code changes from test execution and report CI failures without guessing their cause.
