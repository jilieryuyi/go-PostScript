# Increment 2089 — flushfile retry after published-output error

## Scope
Extend the VM integration regression for a shared ReadWrite endpoint whose Flush publishes output and then reports a transient error.

## Changes
- Extend the existing `TestFlushFileOperatorSharedPublishThenErrorPreservesOperandAndReadability` in `vm/vm_test.go`.
- Read the byte published by the failed Flush once, then retry `flushfile` and verify the retry leaves no duplicate readable byte.
- Verify the successful retry consumes only the file operand and does not leave pending output.
- Verify the previously published byte is readable exactly once; the next VM `read` reports EOF.
- Reuse the existing endpoint helper and test function; no additional test file or production change.

## Validation
- [x] Regression assertions authored.
- [ ] Focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI terminal validation pending.
- Source commit: `233c133da50ed46d2f0005b72e8c89d01419d622`.

## Status
Regression authoring complete; runtime and hosted CI validation pending.
