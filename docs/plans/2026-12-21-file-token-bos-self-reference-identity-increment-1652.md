# Increment 1652 — file token BOS self-reference identity

## Goal
Verify that a self-referential BOS array read through file-form `token` is converted into a finite object wrapper whose runtime array points back to itself.

## Scope
- One BOS array record whose sole element references the same record.
- Assert a one-element runtime array and pointer identity of its self-reference.
- Assert success flag and exact byte boundary after the sequence.
- Reuse vm/vm_test.go.

## Implementation and validation
- [x] Add self-referential BOS file-token fixture.
- [x] Assert runtime array payload and one-element length.
- [x] Assert the child points to the same runtime array pointer.
- [x] Assert true flag and post-sequence sentinel.
- [x] Reuse vm/vm_test.go; no new test file/helper.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Focused self-reference identity integration coverage committed directly to main; hosted validation pending.
