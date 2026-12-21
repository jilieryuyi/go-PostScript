# Increment 1867 — no-progress Flush recovery preserves byte ordering

## Goal
Verify that a failed input Flush caused by repeated zero-progress reads preserves wrapper pushback without reordering or duplicating subsequent input.

## Scope
- Extend the existing `TestFileFlushReturnsNoProgressAndPreservesInputState` in `object/object_test.go`.
- After `io.ErrNoProgress`, read the pushed-back byte exactly once, then read the remaining underlying byte.
- Retry Flush and verify the existing stable EOF assertions continue to hold.
- Reuse existing fixture and test file; no new test file and no production change unless the regression reveals a defect.

## Validation
- [ ] gofmt
- [ ] focused File Flush test
- [ ] full `go test ./...`
- [ ] Race
- [ ] configured Fuzz and Vet
- [ ] hosted Go CI
- [ ] coverage gates

## Progress
- [x] Regression assertions added to existing test.
- [ ] Validation and CI acceptance pending.
