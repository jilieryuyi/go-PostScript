# Increment 1872 — Close preserves a lone partial shared Flush error

## Goal
Cover Close's single-error branch when a shared ReadWrite output Flush publishes only a prefix and fails, but the underlying endpoint Close succeeds.

## Scope
- Add one regression test beside existing File Close tests in `object/object_test.go`.
- Reuse `sharedFlushAppendStream`; no new fixture or test file.
- Assert the Flush cause is returned unchanged/discoverable, endpoint Close still runs successfully, partial publication remains accurately accounted for, no input drain occurs, wrapper state is released, and repeated Close does not retry endpoint operations.
- No production changes unless a defect is exposed.

## Validation
- [ ] gofmt (not run in this environment)
- [ ] focused Close tests (not run in this environment)
- [ ] full `go test ./...`
- [ ] Race, configured Fuzz, Vet, coverage gates
- [x] Hosted Go CI #5268 (`50865734550`) created for test commit `6dc78897`; its `test` job is queued with no executed steps.

## Progress
- [x] Regression test added using the existing shared endpoint fixture.
- [ ] Validation and CI acceptance pending.
