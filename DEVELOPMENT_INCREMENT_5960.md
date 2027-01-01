# Increment 5960 — isolate nested bracket-array mark boundaries

## Goal

Verify that nested source-level array literals use independent operand-stack marks and that each `counttomark` resolves to the nearest active mark.

## Changes

- Add a nested-array execution case with `counttomark` inside both inner and outer arrays.
- Verify the inner array contains its own count result, while the outer count includes the completed inner array as one operand.
- Verify the caller's pre-existing operand remains untouched.

## Validation

The latest root `debug.log` confirms the six-test VM array-literal suite passed after commit `8b8b8577e8661025e86aa5acba76ef17b65b07c1`. This new nested-boundary regression is implemented in this increment and awaits local execution.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterNestedArrayLiteralMarkBoundariesAreIsolated$' -count=1 -timeout=120s
```
