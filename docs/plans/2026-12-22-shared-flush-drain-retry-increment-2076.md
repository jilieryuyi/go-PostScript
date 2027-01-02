# Increment 2076 — Shared Flush drain retry after transient read error

## Scope
Verify that a transient non-EOF input error during shared ReadWrite Flush can be retried without losing wrapper pushback or duplicating pending output.

## Work
- [x] Add a recoverable shared reader/writer endpoint with staged output publication.
- [x] Arrange an unread pushback byte before Flush.
- [x] Publish staged output, then inject a one-shot input drain error.
- [x] Verify Flush returns the original error and preserves the unread byte.
- [x] Retry Flush and verify remaining input and published output are drained to EOF without duplicate pending data.
- [x] Reuse vm/vm_test.go; no production change or extra test file.
- [ ] Run focused/full Go tests, Race, configured Fuzz, Vet, coverage, and inspect/repair hosted CI.

## Implementation
- Test commit: 4fe3d072b4a98d613c9fd3bd3ce3ce8875133050.
- Audit: Flush returns a non-EOF reader error before clearing pushback state. On retry, the reader resumes and the successful drain clears pushback and retains EOF.

## Status
Regression authoring complete. Runtime validation and hosted CI pending; no test pass is claimed.
