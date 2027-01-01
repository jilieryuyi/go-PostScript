# Increment 5981 — zero-count integer copy at full stack capacity

## Goal

Cover zero-count integer `copy` when the operand stack is already full.

## Changes

- Add `TestIntegerCopyZeroCountSucceedsAtFullOperandStackCapacity` to `vm/dictionary_literal_test.go`.
- Fill the operand stack with a mark, an integer, and a zero count.
- Assert that `copy` succeeds without allocating stack capacity, consumes the count operand, and preserves the preceding operands unchanged.

## Validation

Local Go execution is pending.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestIntegerCopyZeroCountSucceedsAtFullOperandStackCapacity$' -count=1 -timeout=120s
```
