# Increment 5988 — verify zero-count copy with no source operands

## Goal

Exercise the boundary case where the integer-count form of `copy` receives only its count operand and that count is zero.

## Changes

- Add `TestIntegerCopyZeroCountSucceedsWithoutSourceOperands` to `vm/dictionary_literal_test.go`.
- Use an operand stack with capacity one, containing only integer zero.
- Verify `copy` succeeds and consumes the count, leaving an empty operand stack.

## Validation

Local Go execution is pending.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestIntegerCopyZeroCountSucceedsWithoutSourceOperands$' -count=1 -timeout=120s
```
