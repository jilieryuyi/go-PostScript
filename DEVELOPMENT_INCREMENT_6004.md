# Development Increment 6004: Dictionary copy operand underflow

## Goal
Ensure the dictionary/general-object copy operator does not mutate the operand stack when it lacks the operands needed to dispatch the operation.

## Changes
- Cover an empty operand stack.
- Cover a single non-integer operand, which cannot satisfy the source/destination pair.
- Verify the original stack depth and operand remain unchanged after failure.

## Validation
**VERIFIED:** the repository-root `debug.log` records the focused test passing (`vm 0.260s`, exit 0).

```sh
go test ./vm -run '^TestDictionaryCopyOperandUnderflowPreservesStack$' -count=1 -timeout=120s
```
