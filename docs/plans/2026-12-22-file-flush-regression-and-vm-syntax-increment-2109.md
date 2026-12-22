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


## Increment 2110 — Reconcile latest reported rerun
- [x] Rechecked main's current File.Flush implementation: the ordinary reader data+non-EOF-error path returns the first error without issuing a recovery read; a retry drains the remaining data and EOF.
- [x] Rechecked shared ReadWrite ordering: output Flush publishes staged bytes first, then the shared-endpoint/deferred-error guard returns the original input error without probing the reader; this leaves newly published bytes available and preserves wrapper pushback plus pendingErr.
- [x] Rechecked Close: it performs the output Flush, then clears all wrapper and endpoint references even when Close reports an error.
- [x] Confirmed both affected shared regression tests assert sharedIO before exercising the path.
- [x] Inspected vm/vm_test.go lines 35386–35430; the reported t.Run closure is syntactically balanced (`})`). A standalone Go parser/gofmt check of the same multiline closure shape succeeds. The complete repository test suite cannot be executed in this remote GitHub-edit environment.
- [ ] Obtain a fresh local go test run against this exact main commit to determine whether the reported diagnostics predate the current commits or whether another source-level issue remains.
- Note: the current code and test source were re-read from main after the reported diagnostics. No test expectation was weakened and no CI result was used.
