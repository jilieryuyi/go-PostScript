# Increment 5960 — isolate nested bracket-array mark boundaries

## Goal

Verify that nested source-level array literals use independent operand-stack marks and that each `counttomark` resolves to the nearest active mark.

## Changes

- Add a nested-array execution case with `counttomark` inside both inner and outer arrays.
- Verify the inner array contains its own count result, while the outer count includes the completed inner array as one operand.
- Verify the caller's pre-existing operand remains untouched.

## Validation

The focused local command included this corrected regression and passed as part of the five-test array-boundary run recorded in the repository-root `debug.log` (`vm` package, 5.015s).

**Status: VERIFIED.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterNestedArrayLiteralMarkBoundariesAreIsolated$' -count=1 -timeout=120s
```
