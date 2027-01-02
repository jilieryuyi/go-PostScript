# Increment 2036 — Basic operand stack operator capacity and atomicity

## Scope
Audit the basic operand-stack operators `dup`, `exch`, and `count` for capacity boundaries, underflow, and object representation preservation.

## Work
- Cover `dup` and `count` at full operand-stack capacity.
- Cover `exch` underflow without operand mutation.
- Cover `exch` at exact capacity with mixed objects, preserving composite identity and executable metadata.
- Keep all regression cases grouped in `vm/vm_test.go`; avoid another test file.
- No production change unless tests expose a concrete defect.

## Acceptance / progress
- [x] Added full-capacity `dup` failure and exact stack snapshot assertion.
- [x] Added full-capacity `count` failure and exact stack snapshot assertion.
- [x] Added one-operand `exch` underflow atomicity assertion.
- [x] Added exact-capacity `exch` order, composite identity, and metadata assertion.
- [x] Reused existing `vm/vm_test.go`; no production change.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Record hosted CI terminal result for the final source SHA.

## Status
Test implementation committed directly to `main`. Runtime validation has not been executed in this workflow; no test pass is claimed. Hosted CI queue remains pending.
