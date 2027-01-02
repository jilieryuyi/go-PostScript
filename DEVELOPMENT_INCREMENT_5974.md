# Increment 5974 — copy an array delimiter as an operand value

## Goal

Cover the integer-count form of PostScript `copy` when the selected operand range includes the active source-array delimiter.

## Changes

- Add `TestInterpreterArrayLiteralCopyCanCopyDelimiterAsValue` using `41 [ 1 2 copy ]`.
- Verify that `copy` duplicates the delimiter as an ordinary array element while preserving the original delimiter at its structural boundary.
- Check the resulting array contents and the pre-existing operand prefix.

## Validation

Local Go execution is pending.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralCopyCanCopyDelimiterAsValue$' -count=1 -timeout=120s
```
