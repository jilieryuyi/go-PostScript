# Increment 1651 — file token BOS shared-array identity

## Goal
Verify that file-form `token` preserves BOS array-reference identity through parsing and object conversion, while keeping equal-content but separately addressed arrays distinct.

## Scope
- Two top-level array records referencing the same subsidiary integer record.
- A control case with two distinct array records containing equal integer values.
- Assert runtime array payload identity, contents, success flag, and post-sequence sentinel.
- Keep all VM file-token tests in vm/vm_test.go.

## Implementation and validation
- [x] Add shared-reference BOS file-token fixture.
- [x] Add distinct-record/equal-content control fixture.
- [x] Assert shared aliases have the same runtime array identity and distinct records do not.
- [x] Assert both array contents, true flag, and exact trailing sentinel.
- [x] Reuse vm/vm_test.go; no new test file/helper.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Focused shared-array identity integration coverage committed directly to main; hosted validation pending.
