# Increment 1874 — Close releases shared pushback state

## Goal
Ensure closing a shared ReadWrite File with an unread byte pending releases the buffered byte and prevents any post-close read/unread access.

## Scope
- Add a regression test beside existing File Close tests in `object/object_test.go`.
- Reuse `sharedFlushAppendStream`; do not add a fixture or test file.
- Read one byte, UnreadByte, then Close. Verify endpoint lifecycle counts, complete wrapper-state cleanup, closed-file errors from Read and UnreadByte, and idempotent repeated Close.
- No production change unless the test exposes a defect.

## Validation
- [ ] gofmt (not run in this environment)
- [ ] focused Close/UnreadByte tests
- [ ] full `go test ./...`
- [ ] Race, configured Fuzz, Vet, coverage gates
- [x] Hosted Go CI #5270 (`50866252809`) created for test commit `0a7e8882`; job state pending recheck.

## Progress
- [x] Regression test added in existing object test file.
- [ ] Validation and CI acceptance pending.
