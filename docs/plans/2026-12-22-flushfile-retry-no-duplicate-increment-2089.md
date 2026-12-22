# Increment 2089 — flushfile retry after published-output error

## Scope
Extend the VM integration regression for a shared ReadWrite endpoint whose Flush publishes output and then reports a transient error.

## Changes
- Extend the existing `TestFlushFileOperatorSharedPublishThenErrorPreservesOperandAndReadability` in `vm/vm_test.go`.
- Clear the simulated transient endpoint error and retry `flushfile` before reading.
- Verify the successful retry consumes only the file operand and does not leave pending output.
- Verify the previously published byte is readable exactly once; the next VM `read` reports EOF.
- Reuse the existing endpoint helper and test function; no additional test file or production change.

## Validation
- [x] Regression assertions authored.
- [ ] Focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI terminal validation pending.
- Source commit: `eec5b9f07c600b8ee1da54f6a506237a454ee5b2`.

## Status
Regression authoring complete; runtime and hosted CI validation pending.
