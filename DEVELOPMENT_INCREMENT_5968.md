# Increment 5968 — distinguish copied marks from array delimiters

## Goal

Verify that `index` may copy an array delimiter mark as an ordinary array element without confusing the copied mark with the original delimiter.

## Changes

- Add a regression for `41 [ 1 2 2 index ]`.
- Check that the resulting array contains integers 1 and 2 followed by a copied mark object.
- Confirm that array completion consumes only the original boundary and preserves the pre-existing operand.

## Validation

Local Go execution is pending. No pass is claimed.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralIndexCanCopyDelimiterAsValue$' -count=1 -timeout=120s
```
