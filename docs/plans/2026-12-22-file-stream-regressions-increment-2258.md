# Increment 2258 — File stream and binary search regressions

## Evidence
The latest test run reports 52 failed cases. The user supplied the final three examples: deferred EOF availability after pushback consumption, `writestring` leaving a shared unread byte visible, and binary `anchorsearch` returning correct bytes but failing a nil-versus-empty slice comparison.

## Changes
1. `object/file.go`: `BytesAvailable` treats `pendingErr == io.EOF` with no queued pushback as EOF even if `canUnread` still records the last byte's read history.
2. `object/file.go`: extracted the locked write implementation and added `WriteDiscardingUnread`. The normal `Write` contract remains unchanged for callers that intentionally preserve shared pushback. The new path discards queued pushback only after a positive committed write.
3. `vm/operator.go`: `writestring` and `writehexstring` use `WriteDiscardingUnread`.
4. `vm/vm_test.go`: compare binary search output using `bytes.Equal`, which correctly treats nil and empty slices as equal byte sequences.
5. `object/object_test.go`: added direct coverage for a committed shared write discarding unread input.

## Status
- [x] Addressed all three supplied failure examples.
- [x] Tests remain in existing module test files.
- [ ] Run focused object/VM regressions and the full suite.
- [ ] Inspect complete output for the other 49 reported failures; only the final three examples were provided.
- CI results ignored.
