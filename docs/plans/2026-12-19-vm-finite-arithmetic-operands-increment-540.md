# Increment 540 — reject non-finite arithmetic operands

## Goal
Make binary arithmetic input validation consistent with the VM's finite-real policy and ensure failures preserve operands.

## Inspection finding
- `binaryNumeric` rejects NaN/Inf results but its shared `numeric` helper accepts NaN/Inf real payloads.
- This allows cases such as `1 div +Inf` to produce finite zero despite a non-finite input.
- Unary numeric operations already reject non-finite inputs. Restrict the binary helper to finite reals as well.

## Checklist
- [x] Make numeric operand extraction reject NaN and positive/negative infinity.
- [x] Cover add/sub/mul/div with NaN and both infinities.
- [x] Cover finite-input arithmetic overflow (e.g. max float multiplied by two).
- [x] Assert all rejected operations preserve both operands.
- [ ] Keep tests grouped in `vm/vm_test.go`.
- [ ] Record CI state and validation limits.

## Implementation record
- The shared `numeric` helper now rejects NaN and positive/negative infinity in Real operands; this applies to add/sub/mul/div and their division precheck.
- Added grouped tests for every binary arithmetic operator with NaN and both infinities, asserting operand-stack preservation.
- Added overflow-result tests for addition, subtraction, multiplication, and division, also asserting operands remain intact.
- Tests remain in `vm/vm_test.go`; no new test file was created.
- Local gofmt and Go tests have not been executed through this GitHub connection; no pass is claimed.
- Go CI Run `50421176105` and Runner Diagnostic Run `50421176183` are queued for test commit `9bf4fbb`; both jobs currently have no steps. The earlier CI runs for increments 538/539 ended in failure with empty step lists, exposing no Go test output or actionable cause.

## Validation policy
Do not claim local Go tests passed unless actually executed. CI failure does not block subsequent development.
