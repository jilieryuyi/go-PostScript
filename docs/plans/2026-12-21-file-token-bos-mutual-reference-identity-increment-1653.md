# Increment 1653 — file token BOS mutual-reference identity

## Goal
Exercise a two-node BOS array cycle through file-form `token`, ensuring object conversion closes the second node's back-edge onto the original runtime array.

## Scope
- First BOS array references a second array record.
- Second array references the first array record.
- Verify both runtime arrays are finite one-element arrays and the back-edge preserves first-array pointer identity.
- Verify success flag and exact post-sequence byte boundary.
- Keep coverage in vm/vm_test.go.

## Implementation and validation
- [x] Add a two-record mutual-reference BOS file-token fixture.
- [x] Assert the two runtime array nodes and their one-element shape.
- [x] Assert the cycle-closing edge points to the original first runtime array.
- [x] Assert true flag and trailing sentinel.
- [x] Reuse vm/vm_test.go; no new test file/helper.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Focused two-node cycle identity integration coverage committed directly to main; hosted validation pending.
