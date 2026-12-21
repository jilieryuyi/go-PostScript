# Increment 2039 — dictstack exact-capacity replacement and tail preservation

## Scope
Extend the `dictstack` audit to cover replacing its sole input operand when the operand stack is exactly full, while preserving unused destination-array elements.

## Work and acceptance
- [x] Verify `dictstack` succeeds when its array operand fills the operand stack to exact capacity.
- [x] Verify the input operand is replaced by the returned prefix view without changing operand depth.
- [x] Verify dictionary entries are copied bottom-to-top and retain dictionary identity.
- [x] Verify destination-array elements beyond dictionary depth remain unchanged.
- [x] Verify source dictionary-stack depth remains unchanged.
- [x] Keep related regression coverage in existing `vm/vm_test.go`.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Record hosted CI terminal result for the final source SHA.

## Status
Test committed directly to `main` in `35f6c9424a6d53d53dc6e1f44b856d6f3355dc88`. No production code change or additional test file. Runtime validation has not been executed in this workflow; no test pass is claimed.
