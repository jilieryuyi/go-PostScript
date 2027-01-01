# Increment 5967 — detect array delimiter displacement by roll

## Goal

Exercise operand-stack rotation across a source array's delimiter and verify that array completion detects the displaced boundary rather than silently constructing a malformed array.

## Changes

- Add a regression for `41 [ 1 2 3 4 5 1 roll ]`.
- Verify that `roll` may move the ordinary operand-stack mark, array completion reports `ErrUnmatchedMark`, and the exact rotated stack (including the pre-existing prefix) remains observable.
- Keep the regression beside the existing array-literal operand-boundary tests.

## Validation

The user-provided repository-root `debug.log` records the focused command completing successfully: `ok github.com/jilieryuyi/go-PostScript/vm 2.802s` (exit 0).

**Status: VERIFIED (user-provided local test log).**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralRollCannotMoveDelimiterSilently$' -count=1 -timeout=120s
```
