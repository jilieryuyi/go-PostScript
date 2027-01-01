# Increment 5958 — preserve PostScript mark semantics in bracket arrays

## Goal

Make source-level `[ ... ]` construction expose the same operand-stack mark boundary as PostScript's `mark ... ]` semantics.

## Changes

- Push a real `MarkKind` operand when opening a source bracket array.
- Require the matching mark at the recorded operand depth when closing the array.
- Collect only values above that mark and replace the complete marked range with one non-executable runtime array.
- Add a regression proving that `41 [ pop ]` reports `ErrUnmatchedMark` while preserving the caller's pre-existing `41` operand.

## Validation

The latest root `debug.log` was read. It contains passing DeviceN and 55-sample EPS/PDF corpus tests, including Dragon6, but it contains no VM bracket-array test invocation. The existing array-literal tests and the new mark-boundary regression therefore remain pending local validation.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^(TestInterpreterEvaluatesArrayLiteralElements|TestInterpreterBuildsNestedAndEmptyArrayLiterals|TestInterpreterArrayLiteralPreservesStackPrefixAndProcedureValues|TestInterpreterArrayLiteralUsesOperandMarkBoundary)$' -count=1 -timeout=120s
```
