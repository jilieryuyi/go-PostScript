# Increment 1873 — Close after successful shared Flush

## Goal
Verify that a successful shared ReadWrite File.Flush followed by Close performs the endpoint's final Flush/Close lifecycle without draining input a second time or retaining EOF/pushback state.

## Scope
- Add one regression test in the existing File Close group in `object/object_test.go`.
- Reuse `sharedFlushAppendStream`; no new fixture or test file.
- Verify explicit Flush publishes and drains the staged payload once, latches EOF, Close invokes one final writer Flush and one endpoint Close, Close does not re-read input, clears all wrapper state, and repeated Close is idempotent.
- No production changes unless a defect is exposed.

## Validation
- [ ] gofmt (not run in this environment)
- [ ] focused Close/Flush tests (not run in this environment)
- [ ] full `go test ./...`
- [ ] Race, configured Fuzz, Vet, coverage gates
- [x] Hosted Go CI #5269 (`50865974124`) created for test commit `1226841d`; its `test` job is queued with no executed steps.

## Progress
- [x] Regression test added using existing shared endpoint fixture.
- [ ] Validation and CI acceptance pending.
