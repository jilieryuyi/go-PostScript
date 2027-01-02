# Increment 1588 — Standard PostScript for and forall control operators

## Goal
Close the confirmed standard-operator coverage gap for PostScript `for` and `forall` in the VM.

## Evidence
- The standard operator registry registers `if`, `ifelse`, `repeat`, `loop`, `exit`, `stop`, and `stopped`.
- The registry does not register `for` or `forall`.
- Existing consolidated VM tests exercise the implemented control-flow operators extensively, but there are no `for` or `forall` execution tests.

## Work plan
1. Specify `for` operand order, integer/real numeric handling, positive/negative increments, inclusive limit checks, zero increment rejection, and finite-result behavior against the PostScript Language Reference.
2. Extend private execution markers/continuations so `for` remains bounded by the existing execution stack and execution budget, and interacts correctly with `exit`, `stop`, nested loops, and errors.
3. Implement `forall` over supported composite types. Define iteration order and snapshot behavior for arrays, strings, and dictionaries; enforce access rules and preserve stack state on validation/scheduling failures.
4. Add grouped table-driven and integration tests to the existing `vm/vm_test.go`; do not create separate test files per operator.
5. Run formatting, full tests, race, fuzz, Vet, and existing 100% Lexer/Parser statement-coverage gates in hosted CI.

## Acceptance
- Both operators are present in the standard registry and callable through normal PostScript source execution.
- Operand order, iteration order, termination, type/access errors, and failure atomicity match the documented semantics.
- Control-flow interactions remain bounded and existing control-operator regressions remain green.
- Hosted CI completes successfully before marking this increment accepted.

## Progress
- [x] Confirmed missing registrations and missing execution tests.
- [x] Implement `for`.
- [ ] Implement `forall`.
- [ ] Add grouped tests in `vm/vm_test.go`.
- [ ] Hosted CI acceptance.


## Final validation
- [x] `for` and `forall` are registered in the standard operator registry.
- [x] `for` handles inclusive positive/negative numeric ranges, rejects zero increments, preserves integer precision, supports `exit`, and remains bounded by execution budget.
- [x] `forall` snapshots arrays/procedures, strings, and dictionaries; enforces read access; yields string bytes as integers and dictionary key/value pairs in insertion order.
- [x] Grouped VM regression tests remain in `vm/vm_test.go`.
- [x] CI #4131 passed all gates, including formatting, full tests, race, three fuzz jobs, Vet, and Lexer/Parser 100% statement coverage.
- [x] Increment 1588 accepted.
