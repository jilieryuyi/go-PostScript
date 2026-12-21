# Increment 1819 — guard flushfile against readers that make no progress

## Goal
Prevent `File.Flush` from looping forever when an underlying `io.Reader` repeatedly returns `(0, nil)` while the file input is drained. Return `io.ErrNoProgress` after a bounded number of consecutive empty reads and preserve wrapper state so a later retry can continue.

## Scope
- Replace the unbounded `io.Copy` drain in `object/file.go` with a bounded read loop that preserves EOF and non-EOF error behavior.
- Reject invalid reader counts consistently with `File.Read`.
- Add focused tests to existing `object/object_test.go`: bounded no-progress failure, preserved pushback/deferred state, and successful retry after the reader resumes.
- Run gofmt, focused/full tests, race, configured fuzz, vet, coverage, and hosted CI; fix evidenced failures.

## Progress
- [ ] Implement bounded input drain in `File.Flush`.
- [ ] Add grouped regression tests in `object/object_test.go`.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, vet, and coverage gates.
- [ ] Inspect and remediate hosted CI results.

Status: planned; implementation pending.
