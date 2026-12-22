# Increment 2239 — Restore caller-owned EOF for string readers

Date: 2026-12-22  
Branch: main

## Problem
The reported failures exposed a regression introduced by Increment 2238: `readstring` and `readhexstring` closed the caller-owned file when EOF followed input consumed by the current invocation. This also caused a host Close error to surface from a string read even though the operator contract requires explicit caller close.

## Contract
- `readstring` and `readhexstring` return a partial substring and false at EOF without closing the file.
- This remains true when the same invocation consumed bytes before EOF, when EOF is deferred after data-plus-error recovery, and when EOF is inherited from readline/token pushback.
- Explicit `File.Close` remains responsible for closing the host resource and propagating its Close error exactly once.
- Other stream operators retain their existing EOF-close behavior.

## Changes
- [x] Removed per-invocation `consumedInput` close ownership from both string readers.
- [x] Route string-reader EOF through the non-closing EOF policy.
- [x] Removed the now-obsolete deferred-data-EOF auto-close helper/policy branch.
- [x] Corrected `TestFileReadOperatorsCloseAfterConsumingFinalInput` to cover only operators that own EOF-close behavior (`readline` and `token`); string-reader lifecycle remains covered by dedicated explicit-close and retry regressions.
- [x] Reused `vm/vm_test.go`; no new test file.

## Plan and status
- [x] Reconcile the new failures against the authoritative Increment 2155/2156/2157 caller-owned-file contract.
- [x] Correct production EOF behavior and remove obsolete policy.
- [x] Correct contradictory EOF-close test matrix.
- [x] Record this correction in the development plan.
- [ ] Run focused VM lifecycle tests and `go test ./... -count=1 -v -timeout 10s`; local runtime execution remains blocked by inability to resolve github.com. CI results are ignored as requested.

## Commits
- Production fix: `c35db57768bfc772f03cd8e228c0ee02f8df18ec`
- Test expectation correction: `1f69c73bd54011efe03d80f43bca7fd056fc6ff9`
- Obsolete helper removal: `72f999eb07cd4ed20cd2cccfef6f8281258fc664`

## Supersession
This increment supersedes Increment 2238's incorrect decision to close a string-reader file when the current invocation consumed input before observing EOF. Increment 2155 and its follow-up contract corrections remain authoritative.


## Follow-up audit — repeated 113-failure report

Date: 2026-12-22

- [x] Re-read the latest `main` implementation of `operatorReadString` and `operatorReadHexString`.
- [x] Confirm both operators call `readStreamByteWithEOFPolicy(..., false)`; neither enables EOF-triggered close.
- [x] Inspect `object.File.Read`: it records/dequeues EOF and deferred errors but does not call `File.Close`.
- [x] Confirm the dedicated explicit-close-error and data-plus-transient-error retry regressions remain present in `vm/vm_test.go`.
- [x] Search all VM Go sources: the only generic helper branch producing `close at EOF` is guarded by `closeAtEOF`; current string-reader call sites pass false.
- [ ] Re-run the reported tests against the exact current `main` HEAD. This environment cannot execute Go tests or obtain a local clone because github.com DNS is unavailable.
- [ ] If the same failures reproduce on this exact HEAD, inspect the complete runtime stack and concurrent file ownership path before changing production code.

Current audited HEAD: `f3a51e382dc2ec157697287f6b6c20509eb1666b`.

Assessment: supplied failure output is inconsistent with the audited source state and may have been produced by a stale checkout or an earlier test run. No speculative production change is justified until the report is reproduced against this HEAD. CI remains out of scope.
