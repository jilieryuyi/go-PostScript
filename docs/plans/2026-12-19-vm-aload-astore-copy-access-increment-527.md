# Increment 527 — aload/astore/copy access semantics

## Goal
Complete VM regression coverage for array and string access restrictions across `aload`, `astore`, and composite `copy`. Validate that read-only sources remain readable, restricted sources cannot be inspected, destinations require write permission, and failures preserve operand stacks and destination contents.

## Inspection findings
- `operatorAload` obtains array values through the managed array read API before replacing the operand with elements plus the original array.
- `operatorAstore` reads the destination array length, checks the full operand count, and requires `ReadWrite` before mutating managed arrays.
- `operatorCopy` reads source composites, then checks destination write access for managed arrays/strings; it preserves operands until successful mutation.
- Existing VM tests cover baseline stack order, capacity, mixed-type copy, and several dictionary copy cases, but do not consolidate `aload`/`astore`/array-string `copy` across the complete access matrix.

## Checklist
- [ ] Add grouped tests in existing `vm/vm_test.go` for `aload` with ReadOnly, ExecuteOnly, and NoAccess arrays.
- [ ] Add grouped tests for `astore` destination access restrictions and operand/content preservation.
- [ ] Add array and string `copy` tests covering ReadOnly source success, ExecuteOnly/NoAccess source rejection, and ReadOnly/ExecuteOnly/NoAccess destination rejection.
- [ ] Assert failed operations preserve exact operand references/order and destination backing contents.
- [ ] Keep tests in the existing VM test file; do not create additional test files.
- [ ] Run gofmt, targeted tests, and full Go tests if a runnable environment is available; do not claim unrun tests passed.
- [ ] Check and record CI; failures do not block subsequent work.
- [ ] Update development plan index, status, and log.

## Validation policy
A checklist item for executed tests is complete only after the command has actually run. CI failures and unavailable logs are recorded separately and do not suspend development.
