# Increment 2501 — File.Flush input-drain state machine audit

## Goal
Audit Flush output publication, buffered-input discard, reader draining, failure recovery, and shared endpoint ordering.

## Checklist
- [x] Audit nil/closed/access checks and ReadWrite output-before-input Flush ordering.
- [x] Audit deferred non-EOF read errors blocking input drain without consuming buffered bytes.
- [x] Audit negative Buffered counts and negative/oversized Discard counts, including accompanying errors.
- [x] Audit partial Discard progress with/without errors and retry without duplicate consumption.
- [x] Audit Reader data+EOF, data+non-EOF error, zero-progress, and invalid count handling.
- [x] Audit 100 consecutive empty-read bound and reset after successful read progress.
- [x] Audit pushback preservation, UnreadByte eligibility, and invalidation after host input progress.
- [x] Audit shared writer publication on successful/failed Flush and retry ordering across input drain failures.
- [x] Cross-check existing grouped regression tests in object/object_test.go; no demonstrated gap or production defect.
- [ ] Local Go test execution pending; connected GitHub repository interface does not provide a local Go shell. CI is ignored.

## Findings
Flush serializes the complete operation and publishes writable output before draining input for ReadWrite files. A pending deferred non-EOF read error blocks input probing, preserving buffered bytes and pushback for the caller while invalidating stale UnreadByte history.

Buffered and Discard counts are validated before being trusted. Partial successful Discard progress invalidates stale host-read history; partial or full progress accompanied by an error is retained for retry without re-discarding consumed bytes. Reader counts outside [0,len(buffer)] are rejected and do not establish terminal EOF. Data+non-EOF error aborts the drain; data+EOF completes it. Consecutive empty reads are bounded at 100 and the counter resets after positive progress.

Failure paths retain wrapper pushback and deferred state as appropriate. Successful completion records flushfile-owned EOF, clears discarded input state, and leaves the file open. Shared endpoint tests exercise output publication before drain failures, repeated partial Flush retries, interleaved writes, and exactly-once byte ordering.

Existing tests cover these transitions, including invalid Buffered/Discard/Read counts and no-progress recovery. No justified source or test changes were identified.

## Status
Static implementation/test audit complete. Runtime verification pending.
