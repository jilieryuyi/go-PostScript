# Increment 5971 — detect negative roll displacement of array delimiters

## Goal

Exercise the negative-direction operand-stack rotation path and ensure it cannot move a source array's delimiter without array completion detecting the broken boundary.

## Changes

- Add `TestInterpreterArrayLiteralNegativeRollCannotMoveDelimiterSilently` using `41 [ 1 2 3 4 5 6 7 -1 roll ]`.
- The roll count includes the original delimiter and all six integer operands, moving the delimiter above the integer values.
- Require `ErrUnmatchedMark` and assert the complete remaining operand-stack order, including the preserved prefix.

## Validation

The initial test sequence used a roll count of six and therefore rotated only the six integers. Increment 5973 corrected the sequence to seven. The user's latest `debug.log` confirms the corrected negative-roll regression passed.

**Status: VERIFIED.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralNegativeRollCannotMoveDelimiterSilently$' -count=1 -timeout=120s
```
