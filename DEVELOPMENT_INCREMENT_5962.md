# Increment 5962 — preserve explicit marks inside bracket arrays

## Goal

Verify that a source-level bracket-array delimiter remains distinct from ordinary `mark` objects created by PostScript code inside that array.

## Changes

- Add a regression that creates an explicit inner mark inside `[ ... ]`.
- Verify `counttomark` resolves to that nearer explicit mark, not the array delimiter.
- Verify closing the array still matches its own delimiter at the original operand depth and retains the explicit mark as an array element.
- Verify a caller operand below the array delimiter remains unchanged.

## Validation

Local Go execution is pending. Earlier `debug.log` output does not include this regression and is not evidence that it passed.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralRetainsExplicitInnerMark$' -count=1 -timeout=120s
```
