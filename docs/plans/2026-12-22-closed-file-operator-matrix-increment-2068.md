# Increment 2068 — closed-file operator behavior matrix

## Scope
Document and regression-test the VM operator contract for a File that has already been closed.

## Work
- [x] Cover rcheck and wcheck returning false for a closed read-write file.
- [x] Cover read returning false without disturbing lower stack values.
- [x] Cover write, bytesavailable, and flushfile rejecting the closed file while preserving all operands.
- [x] Cover closefile as an idempotent operation that consumes only the file operand.
- [x] Keep all cases together in vm/vm_test.go; do not add a test file.
- [ ] Run focused/full Go tests, Race, configured Fuzz, Vet, coverage, and inspect/repair hosted CI.

## Implementation
- Regression test commit: 2b448edd0c92d2ed9e8b50a4c479986fee8d7654.
- Formatting follow-up: 9892620adab2d84d1cd4eeecae8ea2f7d16c8f92.
- No production change was justified by the audited operator implementations.

## Status
Regression authoring and plan documentation complete. Runtime validation and hosted CI are pending; no test pass is claimed.
