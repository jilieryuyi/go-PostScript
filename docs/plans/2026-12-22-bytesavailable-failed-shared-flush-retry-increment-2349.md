# Increment 2349 — BytesAvailable across failed shared Flush publication and retry

## Goal
Cover BytesAvailable transitions when a shared ReadWrite Flush publishes data and returns an error, while wrapper pushback remains queued, and the caller subsequently consumes the published stream and retries Flush.

## Scope
- Module: object.
- Extend TestReadWriteFileSharedFlushFailureAfterPublishPreservesPushbackForRetry in object/object_test.go.
- No production change unless a concrete defect is exposed.
- Ignore CI outcomes.

## Coverage
- After failed Flush, preserve the existing assertion that BytesAvailable counts the retained pushed-back byte.
- After consuming pushback, assert the published byte remains available.
- After consuming the published byte but before observing EOF, assert availability is zero.
- After observing EOF, assert availability is -1.
- Retain the existing successful retry checks for no duplicate publication and stable flushfile EOF ownership.

## Status
- [x] Regression assertions added to existing object test.
- [x] Static review of state transitions and expected availability completed.
- [x] Development plan, status, and log updated.
- [ ] Focused Go test execution pending.
- [ ] go test ./object -count=1 pending.
- [ ] go test ./... -count=1 -v -timeout 10s pending.

## Validation limitation
The connected GitHub repository interface can inspect and update files but has no local Go shell. No runtime test pass is claimed. CI outcomes are ignored.

## Commit
783b5caebee0aa51100b6ce657b2fd15a8df40ff

## Follow-up correction
- The first added post-pushback availability assertion failed because the sharedFlushAppendStream fixture did not implement Len() or Buffered(); for opaque readers, BytesAvailable correctly returns -1 when no pushed-back byte remains.
- Added sharedFlushAppendAvailabilityStream, embedding the existing fixture and exposing Len(), scoped only to this test. This lets the regression assert the published byte (1), drained buffer (0), and observed EOF (-1) without changing unrelated fixtures.
- Correction commit: 95599451eb434d473d6556a3843d3093eb39904a.
