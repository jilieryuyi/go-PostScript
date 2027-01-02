# Increment 2328 — Shared File Close complete wrapper cleanup

## Goal
Strengthen the shared ReadWrite File Close regression when writer Flush and endpoint Close both fail.

## Scope
- Extend the existing shared partial-write Close test in object/object_test.go.
- Seed wrapper-owned EOF ownership, deferred EOF, pushback/coalescing, token recovery, and last-read/unread markers before Close.
- Assert both endpoint errors remain discoverable with errors.Is, endpoint Close still runs after Flush failure, accepted output is published, and all wrapper/endpoint references and markers are cleared.
- Verify repeated Close remains idempotent and does not retry either endpoint operation.
- No new test file and no production change unless a defect is exposed.

## Acceptance
- [x] Reuse existing shared partial-write Close test and sharedFlushAppendStream.
- [x] Assert simultaneous Flush and endpoint Close errors are both preserved.
- [x] Assert all wrapper state, EOF ownership, pushback, and recovery markers are cleared on terminal Close.
- [x] Assert repeated Close does not retry endpoint operations.
- [ ] Run focused TestFileCloseFlushesOutputBeforeClosingResource, go test ./object -count=1, and go test ./... -count=1 -v -timeout 10s locally; ignore CI.

## Status
Regression extension committed; static review complete. Local Go runtime validation pending.

## Implementation
- Test commit: 695998d96ce7e14c95976ba7707481b86b6d4954.
