# Development Increment 5996: Dictionary copy replacement at full capacity

## Goal
Verify the VM `copy` operator handles replacement separately from insertion when the destination dictionary is already at capacity.

## Changes
- Add a VM regression with one source entry and one destination entry using the same key, both dictionaries at capacity one.
- Assert copy succeeds, returns the destination object, replaces the value, retains exactly one entry, and preserves the existing key's insertion position.

## Validation
Run:

```sh
go test ./vm -run '^TestDictionaryCopyReplacementAtCapacityPreservesEntryPosition$' -count=1 -timeout=120s
```

Local execution is pending.
