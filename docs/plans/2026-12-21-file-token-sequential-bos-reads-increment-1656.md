# Increment 1656 — sequential file token BOS reads

## Goal
Verify that repeated file-form `token` calls on the same file consume adjacent BOS sequences independently without losing either decoded root or crossing the next token boundary.

## Scope
- Place two normal-header BOS sequences back-to-back in one readable file.
- Read the first and second sequence in separate `token` executions.
- Verify each one-element wrapper contains its own integer value and each call returns true.
- Verify the byte after both sequences remains untouched.
- Keep tests in vm/vm_test.go.

## Implementation and validation
- [x] Add adjacent BOS sequences with distinguishable integer roots.
- [x] Execute file-form token twice against the same file.
- [x] Assert each result wrapper, integer value, and true flag independently.
- [x] Assert the trailing sentinel after the second sequence.
- [x] Reuse vm/vm_test.go; no new test file/helper.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Sequential BOS file-token integration coverage committed directly to main; hosted validation pending.
