# Increment 5979 — integer-count copy exact-capacity success

## Goal

Cover the success boundary immediately adjacent to the stack-overflow case: integer-count `copy` must succeed when the operand stack has exactly the one additional slot required.

## Changes

- Add `TestIntegerCopySucceedsAtExactOperandStackCapacity` to `vm/dictionary_literal_test.go`.
- Start with a mark delimiter, one integer, and count 2 on a four-entry stack.
- Assert that `copy` fills the final slot and preserves the duplicated operand order, including the mark object.

## Validation

The user-provided root `debug.log` records the focused Go test passing:

```text
ok github.com/jilieryuyi/go-PostScript/vm 2.675s
```

**Status: IMPLEMENTED / USER-REPORTED TEST PASSED.**

Focused command:

```bash
go test ./vm -run '^TestIntegerCopySucceedsAtExactOperandStackCapacity$' -count=1 -timeout=120s
```
