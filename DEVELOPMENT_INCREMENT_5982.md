# Increment 5982 — integer copy rangecheck precedence at full capacity

## Goal

Verify that an invalid integer `copy` count reports `rangecheck` before considering stack capacity.

## Changes

- Add `TestIntegerCopyRangeCheckPrecedesOverflowAtFullStackCapacity` to `vm/dictionary_literal_test.go`.
- Fill the operand stack, then request more copies than the number of available operands.
- Assert that the operator reports PostScript `rangecheck`, not `stackoverflow`, and leaves every operand unchanged.

## Validation

Local Go execution is pending.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestIntegerCopyRangeCheckPrecedesOverflowAtFullStackCapacity$' -count=1 -timeout=120s
```
