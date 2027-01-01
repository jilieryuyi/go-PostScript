# Increment 5971 — detect negative roll displacement of array delimiters

## Goal

Exercise the negative-direction operand-stack rotation path and ensure it cannot move a source array's delimiter without array completion detecting the broken boundary.

## Changes

- Add `TestInterpreterArrayLiteralNegativeRollCannotMoveDelimiterSilently` using `41 [ 1 2 3 4 5 6 -1 roll ]`.
- Verify the negative six-element rotation moves the original delimiter behind the five integer elements.
- Require `ErrUnmatchedMark` and assert the complete remaining operand-stack order, including the preserved prefix.

## Validation

Local Go execution is pending. No pass is claimed.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralNegativeRollCannotMoveDelimiterSilently$' -count=1 -timeout=120s
```
