# Increment 1871 — Close joins partial shared Flush and endpoint Close errors

## Goal
Cover the shared ReadWrite endpoint lifecycle when Close's output Flush publishes only part of staged data and returns an error, and the underlying Close also fails.

## Scope
- Add one regression test beside existing File Close tests in `object/object_test.go`.
- Reuse `sharedFlushAppendStream` and its existing partial-publication controls.
- Assert both error causes remain discoverable with `errors.Is`, partial publication is not misreported as complete, Close does not drain input, all wrapper state is released, and repeated Close does not retry endpoint operations.
- No new fixture/test file and no production change unless a defect is exposed.

## Validation
- [ ] gofmt (not run in this environment)
- [ ] focused Close tests (not run in this environment)
- [ ] full `go test ./...`
- [ ] Race, configured Fuzz, Vet, coverage gates
- [ ] Hosted Go CI registration/result: no run is currently associated with test commit `9c8859a0`; commit status is `pending` with zero reported statuses. Recheck after queue propagation.

## Progress
- [x] Regression test added using existing shared endpoint fixture.
- [ ] Validation and CI acceptance pending.
