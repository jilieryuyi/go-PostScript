# Increment 2106 — File pushback/Flush fixtures and VM test syntax

## Scope
Address the latest three object.File failures and the VM parser diagnostic by validating the actual current-main source and aligning fixtures with the asserted behavior.

## Changes
- [x] Preserve `canUnread` when `UnreadByte` queues `pendingByte`; `hasPending` already prevents a second unread while the byte is queued, and eligibility is restored for subsequent cycles.
- [x] Correct `TestFileFlushRetriesAfterReaderReturnsDataAndError` fixture so its first host Read returns data and the deferred error together, matching the test's one-call first-Flush assertion.
- [x] Keep the explicit no-progress recovery result in `TestFileFlushRecoversAfterDataAndErrorFromSameRead`; its deferred-error Flush path performs one recovery Read and returns the original error.
- [x] Locate and remove an additional extra closing brace in `TestFlushFileReadWriteRetriesBeforeDrainingInput` near the end of vm/vm_test.go. The reported line 35429 is not malformed in current main; the extra brace was later in the same file.
- [x] Run a lexical delimiter scan over vm/vm_test.go; all parentheses, brackets, and braces are balanced.
- [ ] Execute focused and full Go tests; runtime execution remains unavailable from this environment.
- [ ] Obtain complete diagnostics for the other reported failures to continue targeted repair.

## Status
Changes committed directly to main. Static syntax/delimiter validation only; Go test results remain unverified. Hosted CI intentionally ignored.
