# Increment 5989 — preserve dictionary-copy state on capacity failure

## Goal

Verify that the dictionary form of `copy` does not consume its operands or partially modify the destination when the source entries cannot fit.

## Changes

- Add `TestDictionaryCopyCapacityFailurePreservesStackAndDestination` to `vm/dictionary_literal_test.go`.
- Prepare a destination dictionary at capacity with a distinct source-only key.
- Assert the failed copy leaves both operand objects and the destination's original entries unchanged.

## Validation

Local Go execution is pending.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestDictionaryCopyCapacityFailurePreservesStackAndDestination$' -count=1 -timeout=120s
```
