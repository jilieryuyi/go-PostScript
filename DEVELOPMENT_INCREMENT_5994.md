# Development Increment 5994

## Goal

Correct the VM read-only-source dictionary-copy test to match the established `Dictionary.CopyFrom` semantics.

## Findings

`Dictionary.CopyFrom` overwrites keys supplied by the source and retains destination-only keys. It is a merge/overlay operation, not a full replacement.

## Changes

- Correct the `TestDictionaryCopyReadOnlySourceSucceedsAndReturnsDestination` expectations: both the source entry and destination-only entry must remain after a successful copy.
- Continue checking the returned destination operand and that the read-only source remains unchanged.

## Validation

Run the focused test locally:

```bash
go test ./vm -run '^TestDictionaryCopyReadOnlySourceSucceedsAndReturnsDestination$' -count=1 -timeout=120s
```

Local execution is pending; inspect repository-root `debug*.log` after the user runs the command.
