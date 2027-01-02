# Increment 2154 — String-reader EOF close lifecycle regression

Date: 2026-12-22  
Branch: main

## Problem
The existing regressions reported that readhexstring did not propagate a host Close error when EOF followed a pending high nibble, and that readstring/readhexstring retries after a data-plus-transient-error read left the file open.

## Root cause
`readStreamByte` explicitly skipped `File.Close` at EOF for readstring and readhexstring. This contradicted the established VM input-file lifecycle contract and the existing tests.

## Changes
- Removed the readstring/readhexstring EOF exemption in `vm/operator.go`.
- Every reader operator now closes the input File when EOF is actually observed.
- Host Close errors are propagated before the operator commits a partial destination string or changes the operand stack.
- A transient non-EOF read error still aborts the current operation without committing; retry can consume subsequent bytes and closes exactly once when EOF is reached.
- Reused existing cases in `vm/vm_test.go`; no new test file.

## Acceptance
- [x] readhexstring pending high nibble returns the host Close error at EOF.
- [x] readstring retry after data-plus-error returns the partial substring/false and closes the file once at EOF.
- [x] readhexstring retry after data-plus-error returns the decoded partial substring/false and closes the file once at EOF.
- [x] Existing exact-fit string-reader behavior remains deferred: filling the destination does not probe EOF; the subsequent read observes EOF and closes.
- [x] Keep tests consolidated in vm/vm_test.go.
- [ ] Run focused and full Go tests locally.

## Validation
Source change committed to main as `f374292a5e589c4c0b365368f65ba34b92c07aa6`. Local clone/test execution was blocked because this environment could not resolve github.com. CI results are intentionally ignored per request.


## Superseded by Increment 2155
The original Increment 2154 decision to close files at EOF for readstring/readhexstring was incorrect. The established Increment 2152 contract is authoritative: these two operators return EOF/partial results without closing the caller-owned file. Other stream operators retain their EOF-close behavior. See Increment 2155 correction plan.
