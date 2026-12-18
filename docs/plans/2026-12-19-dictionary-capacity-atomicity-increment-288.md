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
- [x] Harden dict/def/store context preconditions.
- [x] Add dict/def/store capacity boundary tests.
- [x] Add VM dictionary-copy success and failure-atomicity tests.
- [x] Archive status and development log.
- [x] Inspect CI; runner failures expose no steps or logs.

## Validation policy
Do not claim gofmt or tests pass without actual execution. CI runner failures do not block implementation.


## Implementation record
- `NewDictionary` now records the logical maximum capacity without eagerly allocating an entry backing array. This avoids enormous up-front allocations for valid large dictionary capacities; entries grow only as inserted.
- `dict`, `def`, and `store` now validate required execution context and stack dependencies before dereferencing them. `def` and `store` also validate dictionary-stack entries before lookup/mutation.
- Added VM tests for zero/exact/negative/maximum-int logical capacities, capacity exhaustion in def/store, dictionary copy merge/replacement, and copy failure atomicity.
- Added an object-level large logical-capacity regression test.
- Object tests remain in `object/object_test.go`; VM tests remain in `vm/vm_test.go`.
- Implementation commits: `2ebe37786638ab85c0148b26dc847e7083352c12`, `a13bbffaff61a3385d6ee5cbfe84991307e6cccd`.
- Test commits: `15bbf53fedb8091137b9f4968a1514044b36ee50`, `c1ee88620108fa6330454cce129928d24a150e33`, `0f584e8fdb760ab55f5903de12c113e9eec8ee21`, `f057547ea9b429423112c03acacf816b3fdde91b`, `e5a437991878399dd2808cbbfe405b0620cff9d9`.
- Formatting and local Go tests have not been run in this environment.


## CI inspection record
- Go CI run `50350136938`, job `155324956733` (`test`): failed; `steps` and `logs_url` are null.
- Runner Diagnostic run `50350136254`, job `155324953365`: failed; `steps` and `logs_url` are null.
- Both runs correspond to VM test commit `e5a437991878399dd2808cbbfe405b0620cff9d9`; no evidence of gofmt or Go test execution.
