# Increment 1650 — nested BOS file-token conversion

## Goal
Verify that file-form `token` converts BOS subsidiary array references into nested runtime arrays, rather than exposing or flattening their record references.

## Scope
- One top-level BOS array reference to a subsidiary integer record.
- Verify the returned runtime shape is an outer one-element array containing a nested one-element array containing integer 42.
- Verify the true result flag and byte immediately following the declared sequence.
- Reuse vm/vm_test.go; no new test file/helper.

## Implementation and validation
- [x] Add nested-array BOS file-token fixture.
- [x] Assert both array levels and integer leaf.
- [x] Assert true flag and exact sentinel preservation.
- [x] Reuse vm/vm_test.go; no new test file/helper.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Nested BOS reference conversion regression committed directly to main; hosted validation pending.
