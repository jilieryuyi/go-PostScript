# Increment 5961 — enforce operand-stack limits for bracket arrays

## Goal

Verify that source-level `[ ... ]` construction respects the configured operand-stack limit both when opening its mark and when replacing the completed mark-delimited contents with the resulting array.

## Changes

- Add a regression where the caller's operand already fills the stack. Opening the array must return `ErrStackOverflow` without consuming or changing that operand.
- Add an exact-capacity regression where the caller prefix, array mark, and evaluated element fill the stack. Closing the array must replace the mark and element with one array without a transient overflow.
- Keep the tests in `vm/dictionary_literal_test.go` alongside the existing array/dictionary literal execution coverage.

## Validation

Local Go execution is pending. The tests are committed as executable regression coverage; no test pass is claimed from the earlier `debug.log`, which predates these cases.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^(TestInterpreterArrayLiteralMarkPushOverflowPreservesOperands|TestInterpreterArrayLiteralReplacesMarkAtOperandStackLimit)$' -count=1 -timeout=120s
```
