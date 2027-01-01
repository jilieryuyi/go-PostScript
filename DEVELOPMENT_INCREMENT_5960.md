# Increment 5960 — isolate nested bracket-array mark boundaries

## Goal

Verify that nested source-level array literals use independent operand-stack marks and that each `counttomark` resolves to the nearest active mark.

## Changes

- Add a nested-array execution case with `counttomark` inside both inner and outer arrays.
- Verify the inner array contains its own count result, while the outer count includes the completed inner array as one operand.
- Verify the caller's pre-existing operand remains untouched.

## Validation

The first focused execution exposed an incorrect assertion in this regression: it treated the nested array at outer index 1 as an integer. The implementation result had the expected array kind; the test now checks integer 1 at index 0, the nested array at index 1, and integer 2 at index 2. The corrected regression still requires local execution.

**Status: ASSERTION CORRECTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterNestedArrayLiteralMarkBoundariesAreIsolated$' -count=1 -timeout=120s
```
