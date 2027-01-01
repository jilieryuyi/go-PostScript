# Increment 5987 — cover the minimum signed copy count

## Goal

Verify that the most negative `int64` value is rejected as PostScript `rangecheck` without mutating the operand stack.

## Changes

- Add `TestIntegerCopyMinInt64CountReturnsRangeCheckWithoutChangingStack` to `vm/dictionary_literal_test.go`.
- Exercise the direct integer-count operator path with `int64(-1 << 63)`.
- Assert the error name and every operand remain unchanged, covering the signed integer boundary rather than only `-1`.

## Validation

Local Go execution is pending.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestIntegerCopyMinInt64CountReturnsRangeCheckWithoutChangingStack$' -count=1 -timeout=120s
```
