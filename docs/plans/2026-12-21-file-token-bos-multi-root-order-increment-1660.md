# Increment 1660 — multi-root BOS file-token ordering

## Goal
Verify file-form `token` converts all declared top-level BOS objects into the result wrapper in their original order.

## Scope
- One normal-header BOS sequence with two top-level records of distinct types.
- Assert the resulting runtime wrapper contains integer 42 followed by boolean true.
- Assert the success flag and following sentinel.
- Keep coverage in vm/vm_test.go.

## Implementation and validation
- [x] Add two-root BOS fixture with distinct scalar types.
- [x] Assert wrapper length, object types, values, and ordering.
- [x] Assert true flag and exact post-sequence sentinel.
- [x] Reuse vm/vm_test.go; no new test file/helper.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Multi-root file-token result ordering coverage committed directly to main; hosted validation pending.
