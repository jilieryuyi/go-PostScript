# Increment 1876 — zero-progress shared write preserves deferred EOF and pushback

## Goal
Verify that a shared ReadWrite endpoint which has reached EOF does not lose its deferred EOF or wrapper pushback when a subsequent write makes zero progress.

## Scope
- Extend the existing shared partial-write fixture in `object/object_test.go`.
- Add one regression covering data+EOF, `UnreadByte`, a zero-progress shared Write, `BytesAvailable`, pushback delivery, and stable EOF.
- Reuse the existing object test file and fixture; no new test file and no production change unless the regression exposes a defect.

## Validation
- [ ] gofmt
- [ ] Focused test: `go test ./object -run TestReadWriteFileZeroProgressWritePreservesDeferredEOFAndPushback`
- [ ] Full `go test ./...`
- [ ] Race, configured Fuzz, Vet, Lexer/Parser 100% coverage gates
- [x] Hosted Go CI #5272 (`50866832091`) created for test commit `b3e227d6`; its `test` job is queued with no executed steps. This is pending, not passing.

## Progress
- [x] Regression test added to `object/object_test.go`.
- [x] Test commit: `b3e227d68ecadfe187530b8d7a7f3287b5f21ffa`.
- [ ] Local execution and hosted CI validation pending.
