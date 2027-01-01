# Increment 5971 — detect negative roll displacement of array delimiters

## Goal

Exercise the negative-direction operand-stack rotation path and ensure it cannot move a source array's delimiter without array completion detecting the broken boundary.

## Changes

- Add `TestInterpreterArrayLiteralNegativeRollCannotMoveDelimiterSilently` using `41 [ 1 2 3 4 5 6 7 -1 roll ]`.
- The roll count deliberately includes the delimiter plus six integers, so the delimiter is actually rotated rather than leaving it below the selected six values.
- Require `ErrUnmatchedMark` and assert the complete remaining operand-stack order, including the preserved prefix.

## Validation

The first local run exposed an incorrect test setup: a count of six selected only the six integers and did not move the delimiter. Increment 5973 corrects the sequence and stack assertions. The corrected negative-roll test remains pending local execution.

**Status: TEST SEQUENCE CORRECTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralNegativeRollCannotMoveDelimiterSilently$' -count=1 -timeout=120s
```
