# Increment 2040 — dictstack view access and empty scope

## Scope
Verify the access-control relationship between a `dictstack` result view and its destination array, and cover the zero-dictionary boundary.

## Work and acceptance
- [x] Verify restricting the returned prefix view also restricts the original destination array.
- [x] Verify writes through either alias are rejected after restriction and access cannot be re-enabled.
- [x] Verify the stored dictionary entry remains unchanged by access restriction.
- [x] Verify an empty dictionary stack and zero-length destination produce a distinct empty shared view.
- [x] Verify access restrictions also propagate for the empty view.
- [x] Keep tests grouped in `vm/vm_test.go`.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Record hosted CI terminal result for the final source SHA.

## Findings
`object.Array.Slice` deliberately shares the `accessState` with its source. The tests document that restricting a `dictstack` result view restricts the destination array too; the relationship is shared, not isolated. No production change was needed.

## Status
Tests committed directly to `main` in `1f4bfb75712590dc2d8ceac3d321ae2712f39721`. Runtime validation has not been executed in this workflow; no test pass is claimed.
