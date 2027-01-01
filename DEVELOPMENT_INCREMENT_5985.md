# Increment 5985 — guard copy against maximum integer counts

## Goal

Verify that the integer-count form of `copy` classifies `math.MaxInt64` as `rangecheck` when the operand stack contains too few source operands, without mutating the stack.

## Changes

- Add `TestIntegerCopyMaxInt64CountReturnsRangeCheckWithoutChangingStack` to `vm/dictionary_literal_test.go`.
- Use a maximum signed 64-bit integer count with only one available source operand.
- Assert the PostScript error is `rangecheck` and every operand remains unchanged.

## Validation

Local Go execution is pending.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestIntegerCopyMaxInt64CountReturnsRangeCheckWithoutChangingStack$' -count=1 -timeout=120s
```
