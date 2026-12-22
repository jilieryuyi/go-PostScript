# Increment 2077 — flushfile VM retry contract audit

## Scope
Audit the complete VM-level `flushfile` retry contract after input-drain failures, including operand-stack atomicity, pushback preservation, recovery, EOF state, and file lifetime.

## Evidence reviewed
- `object/file.go`: `File.Flush` orders output flush before input drain, returns host errors without consuming wrapper pushback, and clears pushback only after a successful drain.
- `object/object_test.go`: grouped tests cover partial/complete/short/zero-progress buffered Discard failures, invalid reader counts, data-plus-error reads, no-progress bounds, output-flush failure, shared endpoint publication, and retry.
- `vm/vm_test.go`: `TestFlushFileOperatorReaderCountAndPartialErrorRecovery` verifies the file operand remains on the stack after a transient drain error and is consumed after a successful retry.
- `vm/vm_test.go`: `TestFlushFileOperatorPreservesPushbackAndDeferredReadError` and `TestFlushFileFailureThenCloseFileClosesPreservedInputState` cover error preservation and subsequent explicit close.
- `vm/vm_test.go`: `TestSharedReadWriteFlushRetryPreservesPushbackAfterDrainError` covers shared-endpoint output publication and retry without duplicate output.

## Result
- [x] Traced the VM operator's success-only operand consumption and error propagation.
- [x] Cross-checked object-level discard/drain failure atomicity and retry coverage.
- [x] Cross-checked VM-level stack preservation, pushback recovery, EOF, and file lifetime.
- [x] No evidence-backed production defect or missing regression was found; no duplicate test was added.
- [x] Kept the existing consolidated `object/object_test.go` and `vm/vm_test.go` test files; no new test file.
- [ ] Runtime tests, Race, configured Fuzz, Vet, coverage, and hosted CI terminal result remain pending.

## CI
- Source commit `4fe3d072b4a98d613c9fd3bd3ce3ce8875133050` has Go CI run #5559 queued; its test job has no Runner steps yet.
- This queued run is not a passing validation. The documentation update will trigger validation for the unchanged source tree; inspect the replacement run and repair any failures.

## Status
Audit complete. Runtime/hosted validation pending.
