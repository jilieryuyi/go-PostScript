# Increment 2153 — STRING READER TRANSIENT-ERROR RECOVERY

Date: 2026-12-22
Branch: main

## Scope

Continue the VM stream-reader lifecycle work after Increment 2152. Investigate recovery and data-preservation semantics for transient reader errors in `readstring` and `readhexstring`, including odd-nibble EOF boundaries. The reported regression targets are:

- `TestReadStringRecoversAfterConsecutiveReaderErrors`
- `TestReadHexStringRecoversAfterConsecutiveErrorsAndOddEOF` (especially the retry-after-error subtest)

## Checklist

- [ ] Reproduce and classify the reported failures against the current `main` source; distinguish stale test output from current source behavior.
- [ ] Trace `object.File.Read` deferred-error delivery through `readStreamByte`, `operatorReadString`, and `operatorReadHexString`.
- [ ] Define whether bytes consumed before a transient error are committed, retained, or intentionally discarded; preserve PostScript operand-stack atomicity.
- [ ] Verify odd-nibble handling when a transient error occurs before/after the high nibble and when EOF follows a retry.
- [ ] Add only evidence-backed regression cases to existing `vm/vm_test.go`; do not create a new test file.
- [ ] Implement the smallest production fix if a reproducible defect is found.
- [ ] Run focused and full local Go tests when a local execution environment is available. CI results are explicitly out of scope.

## Current status

PLANNED. Static source review confirms that `readstring` and `readhexstring` stage bytes locally and commit the destination only after the read loop completes; non-EOF read errors return before that commit. This makes partial-consumption/error-retry semantics the primary audit point, but does not by itself establish the intended contract or justify a production change.

## Acceptance

- Transient errors are surfaced without silently losing or duplicating stream bytes on a subsequent retry.
- Destination string contents and operand stack behavior match the documented operator contract on both error and success paths.
- Odd-nibble EOF padding and the returned completion boolean remain correct.
- Tests remain consolidated in `vm/vm_test.go`.
- Development plan, status, and log are updated; CI is ignored.


## Audit progress

- [x] Traced `object.File.Read` deferred-error delivery through `readStreamByte` and both string operators.
- [x] Inspected the existing consolidated regressions in `vm/vm_test.go`.
- [x] Confirmed the tests intentionally discard bytes consumed by a failed attempt: readstring leaves the destination unchanged across consecutive transient errors; readhexstring discards a pending high nibble on error and retries from the next byte.
- [x] Confirmed the current operator implementations stage destination bytes locally and commit only after success/EOF, matching those regression expectations.
- [x] No evidence-backed production defect or missing test was established by static review; no speculative source edit or extra test file added.
- [ ] Reproduce the reported failures with focused local Go tests; this execution environment cannot resolve github.com, so local checkout/test execution is unavailable in this pass.

Current assessment: the previously reported failures may refer to an earlier source/test state. Do not change the established discard-on-error semantics without a current reproducible failure and a clarified PostScript contract.
