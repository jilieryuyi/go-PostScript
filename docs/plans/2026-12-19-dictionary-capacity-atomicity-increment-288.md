# Increment 288 — dictionary capacity and mutation atomicity

## Goal
Complete capacity-boundary behavior across dictionary APIs and PostScript operators, with special attention to replacement, deletion/reinsertion, bulk copy, and stack preservation on failure.

## Audit findings
- Dictionary API already enforces fixed maximum entry count, replacement without extra capacity, deletion with slot reuse, and preflight checks in CopyFrom.
- Existing object tests cover much of this behavior, but VM-level dict/def/store/copy capacity paths are not comprehensively exercised.
- operatorDict and operatorDef/operatorStore access stack fields without guarding nil execution dependencies; malformed contexts can panic instead of returning VM errors.
- Dictionary copy operator relies on CopyFrom atomicity; explicit operator-level tests should protect destination and operand stack on capacity/access failure.

## Scope
- Add VM tests for dict zero/exact capacity and invalid capacity input, preserving operand on failure.
- Add def/store capacity exhaustion tests and verify operands/current dictionary remain unchanged.
- Add dictionary copy operator tests for replacement, merge, capacity failure atomicity and source/destination permission failures.
- Harden nil execution-context and required stack checks in dict/def/store.
- Keep tests in vm/vm_test.go and object/object_test.go; avoid new test files.
- Archive incremental plan, status, and log.

## Checklist
- [x] Audit existing capacity and CopyFrom implementation.
- [ ] Harden dict/def/store context preconditions.
- [ ] Add dict/def/store capacity boundary tests.
- [ ] Add VM dictionary-copy success and failure-atomicity tests.
- [ ] Archive status and development log.
- [ ] Inspect CI and local test availability; report only verified results.

## Validation policy
Do not claim gofmt or tests pass without actual execution. CI runner failures do not block implementation.
