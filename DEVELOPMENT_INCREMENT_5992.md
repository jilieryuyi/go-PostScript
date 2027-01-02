# Development Increment 5992

## Goal

Verify VM dictionary `copy` failure atomicity when the source dictionary cannot be read.

## Changes

- Add execute-only and no-access source subtests.
- Verify each failed copy preserves both operand-stack objects and the destination's original entry.

## Validation

Run the focused test locally:

```bash
go test ./vm -run '^TestDictionaryCopyUnreadableSourcePreservesStackAndDestination$' -count=1 -timeout=120s
```

Local execution is pending; inspect repository-root `debug*.log` after the user runs the command.
