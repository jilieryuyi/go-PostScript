# Development Increment 6001: Mixed dictionary and array copy operands

## Goal
Verify dictionary `copy` rejects mismatched dictionary/array operands in either source/destination order without consuming the operand stack or changing the dictionary.

## Changes
- Add table-driven coverage for dictionary source with array destination and array source with dictionary destination.
- Assert the type-mismatch error, exact stack preservation, and unchanged dictionary contents.

## Validation
Run:

```sh
go test ./vm -run '^TestDictionaryCopyMixedDictionaryAndArrayPreservesStack$' -count=1 -timeout=120s
```

Local execution is pending.
