# Development Increment 5995: Reject dictionary copy into unreadable destinations

## Goal
Complete VM-level coverage for dictionary `copy` destination access modes. The existing VM regression covers a read-only destination; execute-only and no-access destinations must also reject writes without consuming operands or mutating the destination.

## Changes
- Add a table-driven VM regression for execute-only and no-access destination dictionaries.
- Verify the failed operator preserves both operand-stack objects in their original order, retains the destination entry count, and leaves the destination access mode unchanged.
- Verify the restricted destination remains unreadable through the public `Entries` API.

## Validation
Run:

```sh
go test ./vm -run '^TestDictionaryCopyUnreadableDestinationPreservesStackAndEntries$' -count=1 -timeout=120s
```

Local execution is pending; this increment has not been run in the repository's Go environment.
