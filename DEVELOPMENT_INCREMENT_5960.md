# Increment 5960 — isolate nested bracket-array mark boundaries

## Goal

Verify that nested source-level array literals use independent operand-stack marks and that each `counttomark` resolves to the nearest active mark.

## Changes

- Add a nested-array execution case with `counttomark` inside both inner and outer arrays.
- Verify the inner array contains its own count result, while the outer count includes the completed inner array as one operand.
- Verify the caller's pre-existing operand remains untouched.

## Validation

The root `debug.log` records the six earlier array-literal tests passing, but does not include `TestInterpreterNestedArrayLiteralMarkBoundariesAreIsolated`. The nested-boundary regression therefore remains pending local execution.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterNestedArrayLiteralMarkBoundariesAreIsolated$' -count=1 -timeout=120s
```
