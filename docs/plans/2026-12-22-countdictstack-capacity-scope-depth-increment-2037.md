# Increment 2037 — countdictstack capacity and scope-depth correctness

## Scope
Audit `countdictstack` for operand-stack capacity failure atomicity and accurate reporting of permanent plus temporary dictionary scopes.

## Work and acceptance
- [x] Verify a full operand stack yields `ErrStackOverflow` and retains the exact original operand sequence.
- [x] Verify the reported depth includes initialized permanent dictionaries and a pushed temporary scope.
- [x] Verify the inspection operator does not mutate dictionary-stack depth.
- [x] Keep related regression coverage in existing `vm/vm_test.go`; no extra test file.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Record hosted CI terminal result for the final source SHA.

## Status
Tests committed directly to `main` in `5fa16a6a29cbc9d3a37e4a30239fd7978153fe85`, followed by formatting-only commit `d9f83912ea619d37645488c3727788854e593764`. No production defect was demonstrated, so production code is unchanged. Runtime validation has not been executed in this workflow; no test pass is claimed.
