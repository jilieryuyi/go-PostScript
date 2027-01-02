# Increment 5975 — zero-count copy preserves an active array literal

## Goal

Cover the integer-count `copy` no-op boundary while an executable array literal delimiter is active.

## Changes

- Add `TestInterpreterArrayLiteralCopyZeroCountPreservesDelimiter` using `41 [ 1 0 copy ]`.
- Verify zero-count `copy` leaves the source element and active array delimiter intact so array construction completes.
- Verify the pre-existing operand prefix remains unchanged.

## Validation

The initial test incorrectly expected `1 copy` to select the delimiter. Integer-count `copy` selects the topmost operand values before the count, so it selected the integer `1` instead. The test now covers the valid zero-count boundary rather than asserting an unreachable delimiter-only selection.

Local Go execution is pending.

**Status: CORRECTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralCopyZeroCountPreservesDelimiter$' -count=1 -timeout=120s
```
