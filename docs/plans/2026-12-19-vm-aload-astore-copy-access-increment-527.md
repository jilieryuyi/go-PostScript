# Increment 527 — aload/astore/copy access semantics

## Goal
Complete VM regression coverage for array and string access restrictions across `aload`, `astore`, and composite `copy`. Validate that read-only sources remain readable, restricted sources cannot be inspected, destinations require write permission, and failures preserve operand stacks and destination contents.

## Inspection findings
- `operatorAload` obtains array values through the managed array read API before replacing the operand with elements plus the original array.
- `operatorAstore` reads the destination array length, checks the full operand count, and requires `ReadWrite` before mutating managed arrays.
- `operatorCopy` reads source composites, then checks destination write access for managed arrays/strings; it preserves operands until successful mutation.
- Existing VM tests cover baseline stack order, capacity, mixed-type copy, and several dictionary copy cases, but do not consolidate `aload`/`astore`/array-string `copy` across the complete access matrix.

## Checklist
- [x] Add grouped tests in existing `vm/vm_test.go` for `aload` with ReadOnly, ExecuteOnly, and NoAccess arrays.
- [x] Add grouped tests for `astore` destination access restrictions and operand/content preservation.
- [x] Add array and string `copy` tests covering ReadOnly source success, ExecuteOnly/NoAccess source rejection, and ReadOnly/ExecuteOnly/NoAccess destination rejection.
- [x] Assert failed operations preserve exact operand references/order; verify destination contents wherever the access mode still permits an independent read.
- [x] Keep tests in the existing VM test file; do not create additional test files.
- [ ] Run gofmt, targeted tests, and full Go tests if a runnable environment is available; do not claim unrun tests passed.
- [x] Check and record CI; failures do not block subsequent work.
- [x] Update development plan index, status, and log.

## Validation policy
A checklist item for executed tests is complete only after the command has actually run. CI failures and unavailable logs are recorded separately and do not suspend development.

## Implementation and validation
- Added `TestArrayAndStringBulkOperatorsRespectAccessModes` to the existing `vm/vm_test.go`.
- `aload`: ReadOnly succeeds and preserves PostScript stack order; ExecuteOnly/NoAccess fail without changing operands.
- `astore`: ReadOnly/ExecuteOnly/NoAccess destinations reject writes and preserve the exact operand stack; ReadOnly backing values remain unchanged.
- Array/string `copy`: ReadOnly sources copy successfully and the resulting destination is compared with a source snapshot; ExecuteOnly/NoAccess sources reject reads. ReadOnly/ExecuteOnly/NoAccess destinations reject writes, preserve operands, and retain their access mode; ReadOnly contents are checked unchanged.
- No production changes and no new test files. Tests remain grouped in `vm/vm_test.go`.
- Local gofmt and Go test commands were not executed in the current environment; no test pass is claimed.
- Go CI Runs `50417544318` and `50417567799`, and Runner Diagnostic Runs `50417544333` and `50417567823`, all failed. Job steps and logs were unavailable (`steps=null`, `logs_url=null`); root cause unknown. CI failure does not block further development.
- Test commits: `e0445e4dbd0f8de6ee11958175d397e36c98a7b5`, `115faf31ba2e8259af6c1a94347ef6127646c4c2`.
