# Increment 5984 — reject malformed integer copy counts without stack mutation

## Goal

Ensure the integer-count form of `copy` rejects an operand tagged as an integer when its payload is not an `int64`, without consuming or rearranging operands.

## Changes

- Add `TestIntegerCopyRejectsMalformedIntegerCountWithoutChangingStack` to `vm/dictionary_literal_test.go`.
- Supply an `IntegerKind` object with a string payload as the top count operand.
- Assert that `copy` returns an error and preserves every operand, including the malformed count.

## Validation

Local Go execution is pending.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestIntegerCopyRejectsMalformedIntegerCountWithoutChangingStack$' -count=1 -timeout=120s
```
