# Increment 1870 — Close after shared Flush read error releases state

## Goal
Verify Close remains terminal and releases all wrapper state after a shared ReadWrite Flush fails due to a deferred non-EOF read error.

## Scope
- Add one regression test to the existing `object/object_test.go` File Flush/Close test group.
- Reuse `sharedFlushAppendStream`; no new fixture or test file.
- Verify Close performs its output flush, attempts underlying Close even when Close itself reports an error, preserves the underlying close error, and clears all endpoint/pushback/EOF/error state.
- Verify repeated Close is idempotent and does not close the endpoint twice.
- No production changes unless the test exposes a defect.

## Validation
- [ ] gofmt (not run in this environment)
- [ ] focused Close/Flush regression test (not run in this environment)
- [ ] full `go test ./...`
- [ ] Race, configured Fuzz, Vet, coverage gates
- [x] Hosted Go CI #5266 (`50865247092`) created for test commit `67993094`; its `test` job is queued with no executed steps.

## Progress
- [x] Regression test added to existing object test file using existing shared stream fixture.
- [ ] Validation and CI acceptance pending.
