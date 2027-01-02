# Increment 5964 — preserve enclosing array marks across nested cleartomark

## Goal

Verify that `cleartomark` inside a nested bracket-array literal removes only the nearest explicit mark and does not damage either active array-literal boundary.

## Changes

- Add a nested-array regression with an explicit inner `mark` and `cleartomark`.
- Verify the inner array becomes `[2, 4]`.
- Verify the outer `counttomark` still sees its own delimiter and produces `[1, [2, 4], 5, 3]`.
- Verify a caller operand below the outer delimiter remains unchanged.

## Validation

Local Go execution is pending. The test is committed as executable regression coverage; no pass is claimed.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterNestedArrayCleartomarkPreservesOuterBoundary$' -count=1 -timeout=120s
```
