# Increment 1819 — guard flushfile against readers that make no progress

## Goal
Prevent `File.Flush` from looping forever when an underlying `io.Reader` repeatedly returns `(0, nil)` while the file input is drained. Return `io.ErrNoProgress` after a bounded number of consecutive empty reads and preserve wrapper state so a later retry can continue.

## Scope
- Replace the unbounded `io.Copy` drain in `object/file.go` with a bounded read loop that preserves EOF and non-EOF error behavior.
- Reject invalid reader counts consistently with `File.Read`.
- Add focused tests to existing `object/object_test.go`: bounded no-progress failure, preserved pushback/deferred state, and successful retry after the reader resumes.
- Run gofmt, focused/full tests, race, configured fuzz, vet, coverage, and hosted CI; fix evidenced failures.

## Progress
- [x] Replace unbounded `io.Copy` drain with a bounded read loop; return `io.ErrNoProgress` after 100 consecutive `(0, nil)` reads and reject invalid counts.
- [x] Add regression coverage in `object/object_test.go` for bounded failure, preserved pushed-back input state, and successful retry after the reader resumes.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, vet, and coverage gates.
- [ ] Inspect and remediate hosted CI results.

Status: implementation and regression coverage committed in `9225fe0` and `e1ce509`; validation pending.
