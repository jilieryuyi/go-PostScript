# Increment 5980 — integer-count copy at full stack capacity

## Goal

Verify the zero-additional-capacity success boundary for integer-count `copy`.

## Changes

- Add `TestIntegerCopySucceedsAtFullOperandStackCapacity` to `vm/dictionary_literal_test.go`.
- Prepare a completely full three-entry operand stack containing a mark, an integer, and count 1.
- Assert that `copy` succeeds without requiring a free slot and leaves the expected original and copied values in order.

## Validation

Local Go execution is pending.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestIntegerCopySucceedsAtFullOperandStackCapacity$' -count=1 -timeout=120s
```
