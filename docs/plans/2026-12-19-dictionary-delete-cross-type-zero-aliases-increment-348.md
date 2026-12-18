# Increment 348 — Dictionary Delete across numeric zero aliases

## Goal
Verify Delete uses the same canonical numeric identity as Put/Get for signed zero and exact Integer/Real aliases, while preserving unrelated entries and their insertion order.

## Checklist
- [ ] Add focused cases to existing `object/object_test.go`; do not create a new test file.
- [ ] Verify Real +0 and Real -0 delete the same entry in either direction.
- [ ] Verify Integer zero and both Real signed-zero encodings share one key identity for Delete.
- [ ] Interleave zero aliases with unrelated keys; delete/reinsert aliases and verify remaining entry order and values.
- [ ] Verify absent zero aliases are no-op deletions and preserve the full entry snapshot.
- [ ] Run gofmt, focused tests, and `go test ./...` if a runnable environment is available; otherwise explicitly record unverified status.
- [ ] Append this increment to development status and log; preserve prior history.

## Scope
Test-only increment. CI runner/log infrastructure failures are non-blocking.
