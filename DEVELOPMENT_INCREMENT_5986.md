# Increment 5986 — preserve the operand stack on negative copy counts

## Goal

Verify that a negative integer count passed to the integer-count form of `copy` returns PostScript `rangecheck` without changing the operand stack.

## Changes

- Add `TestIntegerCopyNegativeCountReturnsRangeCheckWithoutChangingStack` to `vm/dictionary_literal_test.go`.
- Exercise the direct operator path with a negative count and one source operand.
- Assert the error name and complete operand stack contents remain unchanged.

## Validation

Local Go execution is pending.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestIntegerCopyNegativeCountReturnsRangeCheckWithoutChangingStack$' -count=1 -timeout=120s
```
