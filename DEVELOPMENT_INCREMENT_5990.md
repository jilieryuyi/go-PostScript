# Increment 5990 — preserve dictionary-copy state for read-only destinations

## Goal

Verify that dictionary `copy` rejects a read-only destination without consuming either operand or changing the destination entries.

## Changes

- Add `TestDictionaryCopyReadOnlyDestinationPreservesStackAndEntries` to `vm/dictionary_literal_test.go`.
- Use matching keys with different values in the source and destination dictionaries.
- Restrict destination access to read-only, invoke `operatorCopy`, and assert the error leaves both stack operands and the original destination value unchanged.

## Validation

Local Go execution is pending.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestDictionaryCopyReadOnlyDestinationPreservesStackAndEntries$' -count=1 -timeout=120s
```
