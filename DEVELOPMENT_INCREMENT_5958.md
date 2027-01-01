# Increment 5958 — preserve PostScript mark semantics in bracket arrays

## Goal

Make source-level `[ ... ]` construction expose the same operand-stack mark boundary as PostScript's `mark ... ]` semantics.

## Changes

- Push a real `MarkKind` operand when opening a source bracket array.
- Require the matching mark at the recorded operand depth when closing the array.
- Collect only values above that mark and replace the complete marked range with one non-executable runtime array.
- Add a regression proving that `41 [ pop ]` reports `ErrUnmatchedMark` while preserving the caller's pre-existing `41` operand.

## Validation

The latest root `debug.log` was read. It confirms the focused DeviceN regression and all 55 deterministic EPS/PDF corpus samples pass, including Dragon6. It contains no VM bracket-array test invocation, so VM validation remains pending. This follow-up additionally covers counttomark observing the real array mark and cleartomark invalidating the closing boundary; the latter must return ErrUnmatchedMark without consuming the caller's pre-existing operand.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^(TestInterpreterEvaluatesArrayLiteralElements|TestInterpreterBuildsNestedAndEmptyArrayLiterals|TestInterpreterArrayLiteralPreservesStackPrefixAndProcedureValues|TestInterpreterArrayLiteralUsesOperandMarkBoundary|TestInterpreterArrayLiteralCountToMarkSeesBoundary|TestInterpreterArrayLiteralClearToMarkInvalidatesBoundary) -count=1 -timeout=120s
```
 -count=1 -timeout=120s
```
