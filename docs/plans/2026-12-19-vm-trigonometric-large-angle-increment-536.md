# Increment 536 — trigonometric degree reduction

## Goal
Avoid intermediate overflow in the VM's PostScript degree-based `sin` and `cos` operators for finite, very large real angles.

## Inspection findings
- `unaryNumericOperator` currently evaluates `math.Sin(n * math.Pi / 180)` and the corresponding cosine expression.
- A finite input near `math.MaxFloat64` overflows during multiplication by `math.Pi`, producing a non-finite result and an erroneous operator failure even though the trigonometric functions are defined for finite angles.
- Reduce the angle modulo 360 degrees before converting to radians. This keeps the intermediate bounded and preserves the degree-based operator contract.
- Existing unary numeric tests are grouped in `vm/vm_test.go`; extend that table/test region rather than adding another file.

## Checklist
- [ ] Reduce finite degree inputs with `math.Remainder(n, 360)` before radians conversion for sin/cos.
- [ ] Add large finite positive and negative angle regression cases for both operators.
- [ ] Verify results against the reduced-angle reference and assert successful stack replacement.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...` when an execution environment is available; never claim unrun tests passed.
- [ ] Record CI run IDs and actual outcomes; CI failures do not block subsequent independent increments.

## Validation policy
Only commands actually executed may be marked passed. Distinguish code changes from test execution and report CI failures without guessing their cause.
