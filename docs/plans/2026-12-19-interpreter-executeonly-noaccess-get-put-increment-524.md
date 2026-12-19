# Increment 524 — ExecuteOnly/NoAccess get and put behavior

## Goal
Verify ordinary get/put operations consistently reject ExecuteOnly and NoAccess arrays, strings, and dictionaries while preserving their operand stacks.

## Checklist
- [x] Inspect operatorGet/operatorPut and managed composite access checks.
- [x] Add ExecuteOnly and NoAccess coverage for array, string, and dictionary get/put.
- [x] Assert failed get/put operations preserve all operands and their order.
- [x] Keep tests in existing vm/vm_test.go; no new test file.
- [x] No production change.
- [ ] Run gofmt, go test ./vm, and go test ./...; not executed through the current GitHub connection.
- [ ] Record CI outcome.

## Findings
- Array.Get, String.Get, and Dictionary.Get enforce read permissions.
- Array.Put, String.Put, and Dictionary.Put enforce ReadWrite permission.
- operatorGet and operatorPut consume operands only after the underlying access succeeds.
- This increment adds explicit VM-operator coverage for ExecuteOnly/NoAccess across all three composite types.

## Implementation
- Added TestPutAndGetRestrictedAccessModesPreserveOperands.
- Source commit: 39a8ab0975bf4b9d604833ead4ab5b12cb98bcc1.
- Local formatting and Go tests: not executed; no passing result is claimed.
- CI: pending.
