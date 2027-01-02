# Increment 1851 — shared Flush errors after publishing readable data

## Goal
Preserve visibility of bytes that a shared endpoint publishes during Flush even when Flush subsequently returns an error.

## Finding and fix
- A Flush implementation can have side effects before returning an error.
- On a shared ReadWrite endpoint, the previous code returned immediately on a Flush error and retained a previously observed read-side EOF.
- That stale EOF hid bytes already published by the failed Flush.
- Invalidate the shared read-side EOF after invoking the output flusher regardless of its returned error. Preserve and return the original Flush error; do not proceed to input draining on failure.

## Tests
- Reuse sharedFlushAppendStream and object/object_test.go.
- Observe EOF after consuming initial data.
- Make output Flush publish staged bytes and then return a sentinel error.
- Verify Flush returns that exact error, the file remains open, published bytes remain readable, and EOF is observed again after they are consumed.

## Progress
- [x] Invalidate stale shared EOF after Flush invocation, including error returns.
- [x] Add regression for bytes published before a Flush error.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, coverage gates, and hosted CI.

Status: implementation committed; validation pending.
