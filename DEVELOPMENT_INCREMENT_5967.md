# Increment 5967 — detect array delimiter displacement by roll

## Goal

Exercise operand-stack rotation across a source array's delimiter and verify that array completion detects the displaced boundary rather than silently constructing a malformed array.

## Changes

- Add a regression for `41 [ 1 2 3 4 5 1 roll ]`.
- Verify that `roll` may move the ordinary operand-stack mark, array completion reports `ErrUnmatchedMark`, and the exact rotated stack (including the pre-existing prefix) remains observable.
- Keep the regression beside the existing array-literal operand-boundary tests.

## Validation

Local Go execution is pending. No pass is claimed.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralRollCannotMoveDelimiterSilently$' -count=1 -timeout=120s
```
