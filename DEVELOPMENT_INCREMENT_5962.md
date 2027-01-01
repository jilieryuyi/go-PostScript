# Increment 5962 — preserve explicit marks inside bracket arrays

## Goal

Verify that a source-level bracket-array delimiter remains distinct from ordinary `mark` objects created by PostScript code inside that array.

## Changes

- Add a regression that creates an explicit inner mark inside `[ ... ]`.
- Verify `counttomark` resolves to that nearer explicit mark, not the array delimiter.
- Verify closing the array still matches its own delimiter at the original operand depth and retains the explicit mark as an array element.
- Verify a caller operand below the array delimiter remains unchanged.

## Validation

The focused regression passed in the five-test local run recorded in the repository-root `debug.log` (`vm` package, 5.015s).

**Status: VERIFIED.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralRetainsExplicitInnerMark$' -count=1 -timeout=120s
```
