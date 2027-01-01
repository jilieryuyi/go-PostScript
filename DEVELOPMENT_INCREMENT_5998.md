# Development Increment 5998: Dictionary copy preserves composite value aliases

## Goal
Verify VM dictionary `copy` preserves the shallow object-reference semantics of composite dictionary values.

## Changes
- Add a VM regression copying a source dictionary containing an array and a nested dictionary.
- Assert the destination retains the original composite pointers and mutations through copied values remain observable through the source dictionary.

## Validation
Run:

```sh
go test ./vm -run '^TestDictionaryCopyPreservesCompositeValueAliases$' -count=1 -timeout=120s
```

Local execution is pending.
