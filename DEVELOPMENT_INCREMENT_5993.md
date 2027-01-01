# Development Increment 5993

## Goal

Verify that VM dictionary `copy` accepts a readable `ReadOnly` source while preserving normal PostScript copy results.

## Changes

- Add a VM-level successful-copy test with a read-only source and writable destination.
- Verify the destination is returned on the operand stack, source entries replace destination-only entries, and the source contents and access mode remain unchanged.

## Validation

Run the focused test locally:

```bash
go test ./vm -run '^TestDictionaryCopyReadOnlySourceSucceedsAndReturnsDestination$' -count=1 -timeout=120s
```

Local execution is pending; inspect repository-root `debug*.log` after the user runs the command.
