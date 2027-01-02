# Increment 5965 — protect enclosing array boundaries from nested cleartomark

## Goal

Verify that a nested array's `cleartomark` cannot consume an enclosing array delimiter when the nested array has no explicit inner mark.

## Changes

- Add a nested source-array regression: `41 [ 1 [ 2 cleartomark ] 3 ]`.
- Verify the inner `cleartomark` consumes only the nearest mark, which is the inner array's delimiter, and that inner-array completion then reports `ErrUnmatchedMark`.
- Verify the outer array delimiter, the already evaluated outer element, and the caller's pre-existing operand remain intact after the failure.

## Validation

Local Go execution is pending. The regression is committed as executable coverage; no test pass is claimed.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterNestedArrayCleartomarkCannotConsumeOuterBoundary$' -count=1 -timeout=120s
```
