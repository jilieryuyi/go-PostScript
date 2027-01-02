# Increment 1818 — empty reads invalidate byte pushback eligibility

## Goal
Pin down `File.Read` behavior when an underlying reader returns `(0, nil)`. An empty read must not be mistaken for EOF, must not cause the wrapper to replay a stale byte through `UnreadByte`, and must allow subsequent input to resume normally.

## Scope
- Add focused `File` tests to the existing `object/object_test.go`; do not create another test file.
- Exercise a successful byte read, a subsequent empty `(0, nil)` read, and `UnreadByte` rejection.
- Verify a later non-empty read succeeds and the wrapper does not retain stale pushback eligibility.
- Verify `(0, nil)` does not set EOF or close the file and is not cached as a terminal condition.
- Run gofmt, focused/full tests, race, configured fuzz, vet, coverage, and hosted CI; fix evidenced failures.

## Progress
- [x] Add focused empty-read state transition tests to `object/object_test.go`.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, vet, and coverage gates.
- [ ] Inspect and remediate hosted CI results.

Status: regression coverage committed in `105d8d3`; validation pending.
