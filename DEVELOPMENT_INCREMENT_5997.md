# Development Increment 5997: Dictionary copy replacement and append order

## Goal
Verify the VM `copy` operator preserves destination insertion order while applying a source dictionary containing both an existing key and multiple new keys.

## Changes
- Add a VM-level regression with two destination entries and a source containing one replacement followed by two new entries.
- Assert the replacement retains its original position, new entries append in source order, all values are correct, and the operand stack returns only the destination dictionary.

## Validation
Run:

```sh
go test ./vm -run '^TestDictionaryCopyPreservesReplacementAndAppendOrder$' -count=1 -timeout=120s
```

Local execution is pending.
