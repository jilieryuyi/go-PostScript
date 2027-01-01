# Increment 5959 — exercise mark operators inside bracket arrays

## Goal

Verify that source-level array construction exposes a genuine operand-stack mark to ordinary PostScript mark operators, not merely an internal continuation depth.

## Changes

- Add a counttomark regression proving it counts values above the bracket-array boundary and that the resulting integer becomes an array element.
- Add a cleartomark regression proving that removing the active array boundary causes closing ] to fail with ErrUnmatchedMark.
- Verify both successful and failing paths preserve the caller's pre-existing operand.

## Validation

The latest root debug.log confirms the focused DeviceN backend test and all 55 deterministic EPS/PDF corpus samples pass, including Dragon6. It does not contain the VM array-literal test invocation; the focused VM suite remains pending local validation.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^(TestInterpreterEvaluatesArrayLiteralElements|TestInterpreterBuildsNestedAndEmptyArrayLiterals|TestInterpreterArrayLiteralPreservesStackPrefixAndProcedureValues|TestInterpreterArrayLiteralUsesOperandMarkBoundary|TestInterpreterArrayLiteralCountToMarkSeesBoundary|TestInterpreterArrayLiteralClearToMarkInvalidatesBoundary)$' -count=1 -timeout=120s
```
