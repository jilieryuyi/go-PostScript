# Increment 1875 — Close releases pushback with deferred EOF

## Goal
Verify Close releases the combined state where a shared endpoint returned its final data together with EOF and the caller then pushed the byte back.

## Scope
- Add a regression test beside existing File Close tests in `object/object_test.go`.
- Reuse `sharedFlushAppendStream` with its existing `eofWithData` mode.
- Verify data+EOF is deferred correctly, UnreadByte can establish pushback while EOF is pending, Close clears both states and endpoints, post-close Read/UnreadByte fail, and repeated Close is idempotent.
- No production changes unless a defect is exposed.

## Validation
- [ ] gofmt (not run in this environment)
- [ ] focused Close/UnreadByte tests
- [ ] full `go test ./...`
- [ ] Race, configured Fuzz, Vet, coverage gates
- [x] Hosted Go CI #5271 (`50866495623`) created for test commit `d854bbec`; its `test` job is queued with no executed steps.

## Progress
- [x] Regression test added in existing object test file using the existing stream fixture.
- [ ] Validation and CI acceptance pending.
