# Increment 540 — reject non-finite arithmetic operands

## Goal
Make binary arithmetic input validation consistent with the VM's finite-real policy and ensure failures preserve operands.

## Inspection finding
- `binaryNumeric` rejects NaN/Inf results but its shared `numeric` helper accepts NaN/Inf real payloads.
- This allows cases such as `1 div +Inf` to produce finite zero despite a non-finite input.
- Unary numeric operations already reject non-finite inputs. Restrict the binary helper to finite reals as well.

## Checklist
- [ ] Make numeric operand extraction reject NaN and positive/negative infinity.
- [ ] Cover add/sub/mul/div with NaN and both infinities.
- [ ] Cover finite-input arithmetic overflow (e.g. max float multiplied by two).
- [ ] Assert all rejected operations preserve both operands.
- [ ] Keep tests grouped in `vm/vm_test.go`.
- [ ] Record CI state and validation limits.

## Validation policy
Do not claim local Go tests passed unless actually executed. CI failure does not block subsequent development.
