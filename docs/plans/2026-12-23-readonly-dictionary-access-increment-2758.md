# Increment 2758 — read-only dictionary access compatibility

## Context

Dictionary access checks must distinguish readability from writability. `ReadOnly` dictionaries remain readable and executable where applicable, and should be accepted by `begin` and `forall`; only `ExecuteOnly` and `NoAccess` are unreadable.

## Scope

- Add regression coverage in the existing `vm/vm_test.go` for read-only dictionaries used with `begin` and `forall`.
- Verify `begin` consumes its operand and pushes the dictionary, then permits normal `end`.
- Verify `forall` visits the read-only dictionary entry.
- Verify neither operator silently changes the dictionary's access mode.
- Do not create a new test file; change production code only if the tests reveal a defect.

## Status

- [x] Increment 2757 full-suite validation recorded from user feedback; no test rerun.
- [x] Reviewed dictionary access semantics: `ReadOnly` is readable; existing `begin` and `forall` checks reject only `ExecuteOnly` and `NoAccess`.
- [x] Added `TestReadOnlyDictionaryAccessAllowsBeginAndForall` to `vm/vm_test.go`.
- [x] Corrected the `begin` test's dictionary-stack capacity: `NewExecutionContext` takes dictionary-stack capacity as its second argument, so the test now allocates sufficient capacity for permanent dictionaries plus the temporary `begin` entry.
- [x] Made the expected post-`begin` dictionary-stack depth relative to the measured pre-execution baseline rather than hard-coding a depth of 4.
- [x] Corrected the `NewExecutionContext` call to `(8, 40, 40)`, matching its `(operandLimit, dictionaryLimit, budget)` signature.
- [x] Increased this focused test's separate `NewInterpreter` execution-stack limit from 16 to 64, so its execution stack is not the limiting resource during `begin` execution.
- [ ] Await user feedback for a fresh `go test ./... -count=1 -v -timeout 300s` run after these test corrections; do not rerun tests already executed by the user.
- Completion: regression implementation and test setup corrections complete; runtime validation pending (about 90%).

## Constraints

Develop directly on `main`. Keep related VM tests together in `vm/vm_test.go`. Avoid unnecessary test files. Ignore all CI results.
