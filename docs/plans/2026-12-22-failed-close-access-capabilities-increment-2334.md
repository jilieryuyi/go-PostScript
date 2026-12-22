# Increment 2334 — Access capabilities after failed Close

## Goal
Specify the observable access-mode and capability state after an underlying endpoint Close failure.

## Scope
- Extend the existing failed-close lifecycle subtest in TestFileCloseLifecycleAndConcurrentRead in object/object_test.go.
- Verify FileAccess remains queryable and unchanged after Close fails.
- Verify CanRead and CanWrite are both false once Close has made the File terminally closed.
- Keep the test in the existing object test file; no production changes and no new test file.

## Acceptance
- [x] Assert ReadOnly access mode survives a failed underlying Close.
- [x] Assert read and write capabilities are revoked after failed Close.
- [ ] Run focused lifecycle test, go test ./object -count=1, and go test ./... -count=1 -v -timeout 10s locally; ignore CI.

## Status
Regression assertion added and source re-read. Local Go runtime validation pending.

## Implementation
- Test change: fa513441db336fef978ad2d1e868407ee429a558.
