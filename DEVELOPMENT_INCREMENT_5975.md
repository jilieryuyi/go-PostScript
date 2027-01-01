# Increment 5975 — copy only the active array delimiter

## Goal

Exercise the boundary case where integer-count `copy` selects exactly the active source-array delimiter and no ordinary array element.

## Changes

- Add `TestInterpreterArrayLiteralCopyCanCopyOnlyDelimiterAsValue` using `41 [ 1 1 copy ]`.
- Verify the copied delimiter is retained as the sole additional array element.
- Verify the original array element and the pre-existing operand prefix remain intact.

## Validation

Local Go execution is pending.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralCopyCanCopyOnlyDelimiterAsValue$' -count=1 -timeout=120s
```
