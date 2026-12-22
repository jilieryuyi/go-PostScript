# Increment 2109 — File Flush regressions and VM test syntax

## Reported failures
- TestFileFlushRecoversAfterDataAndErrorFromSameRead: retry read count was 3 rather than the four-call sequence described by the fixture.
- TestFileReadWriteSharedFlushDefersPublishedBytesBehindPendingReadError: newly flushed bytes were consumed before the deferred input error was observed.
- TestFileReadWriteCloseAfterFlushDeferredReadErrorReleasesState: deferred input error was missing before Close.
- vm/vm_test.go: parser reported a missing comma in the multiline flushfile test.

## Changes
- [x] Normalize the VM test call's closing syntax to the conventional `})` form, removing the unusual trailing-comma form at the reported location.
- [x] Make shared endpoint detection explicit through pointer identity for pointer-backed reader/writer endpoints, with comparable-value fallback.
- [x] Add direct shared-endpoint assertions to both shared Flush regression tests so the critical branch cannot silently be bypassed.
- [x] Keep tests consolidated in object/object_test.go.
- [ ] Re-run focused object and VM tests in a runnable checkout; this remote GitHub edit environment cannot execute repository tests.
- [ ] Reconcile the sequence-reader 3-versus-4 call discrepancy against an actual runtime trace before changing its expectation or fixture. Do not weaken the four-read assertion without evidence.

## Status
Code and regression guards committed directly to main. Runtime validation pending. CI results are intentionally ignored per request.
