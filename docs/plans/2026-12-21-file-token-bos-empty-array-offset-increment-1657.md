# Increment 1657 — file token BOS empty-array offset semantics

## Goal
Lock down the BOS rule that a zero-length array reference has no referenced record range and its offset field is ignored.

## Scope
- One BOS array record with zero length and a deliberately out-of-range all-ones offset.
- Verify file-form token succeeds and produces an empty runtime array.
- Verify true flag and exact post-sequence sentinel.
- Keep tests in vm/vm_test.go.

## Implementation and validation
- [x] Add zero-length array record with maximal unused offset.
- [x] Assert successful file-token conversion to an empty runtime array.
- [x] Assert true flag and trailing sentinel.
- [x] Reuse vm/vm_test.go; no new test file/helper.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Focused empty-array unused-offset protocol coverage committed directly to main; hosted validation pending.
