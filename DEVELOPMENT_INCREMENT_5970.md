# Increment 5970 — detect array delimiter displacement by exch

## Goal

Cover delimiter movement through the ordinary two-element `exch` operator and ensure array completion reports the broken boundary without silently discarding or rearranging the remaining operands.

## Changes

- Add `TestInterpreterArrayLiteralExchCannotMoveDelimiterSilently` for `41 [ 1 exch ]`.
- Require `ErrUnmatchedMark` when `exch` moves the delimiter away from the array's recorded boundary depth.
- Verify the exact remaining stack order: displaced mark, integer 1, and the original integer 41 prefix.

## Validation

Local Go execution is pending. No pass is claimed.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralExchCannotMoveDelimiterSilently$' -count=1 -timeout=120s
```
