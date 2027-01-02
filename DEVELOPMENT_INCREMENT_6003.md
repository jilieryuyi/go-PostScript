# Development Increment 6003: Empty dictionary copy boundaries

## Goal
Verify successful dictionary copy behavior when the source has no entries, including zero-capacity dictionaries.

## Changes
- Assert copying an empty source preserves all destination-only entries and their order and values.
- Assert two empty zero-capacity dictionaries copy successfully and leave the destination on the operand stack.

## Validation
Run:

```sh
go test ./vm -run '^TestDictionaryCopyEmptySourcePreservesDestinationAndSupportsZeroCapacity$' -count=1 -timeout=120s
```

Local execution is pending.
