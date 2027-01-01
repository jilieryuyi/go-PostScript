# Increment 5978 — integer-count copy overflow is non-mutating

## Goal

Verify that the integer-count `copy` capacity check fails before changing any operand, including an active array-literal delimiter.

## Changes

- Add `TestIntegerCopyStackOverflowLeavesOperandStackUnchanged` to `vm/dictionary_literal_test.go`.
- Build a full eight-entry operand stack containing a prefix, a mark delimiter, five values, and the count operand.
- Invoke `operatorCopy` directly, assert `ErrStackOverflow`, and compare every stack entry with its pre-call value.

## Validation

Local Go execution is pending.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestIntegerCopyStackOverflowLeavesOperandStackUnchanged$' -count=1 -timeout=120s
```
