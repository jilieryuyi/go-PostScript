# Increment 5983 — reject non-integer copy counts without stack mutation

## Goal

Ensure the integer-count form of `copy` rejects a real-valued count without consuming or rearranging operands.

## Changes

- Add `TestIntegerCopyRejectsNonIntegerCountWithoutChangingStack` to `vm/dictionary_literal_test.go`.
- Supply a real value as the top count operand.
- Assert that `copy` returns an error and preserves every operand, including the invalid count.

## Validation

Local Go execution is pending.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestIntegerCopyRejectsNonIntegerCountWithoutChangingStack$' -count=1 -timeout=120s
```
