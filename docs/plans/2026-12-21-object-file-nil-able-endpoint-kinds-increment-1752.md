# Increment 1752 — Cover all nil-able endpoint kinds

## Goal
Verify NewFile detects nil-able typed values in all reflect kinds handled by isNilFileEndpoint, rather than only pointer-backed implementations.

## Tests
- Add named function, map, slice, and channel types implementing io.Reader.
- Give each method a panic body so any attempted use before constructor rejection fails loudly.
- Assert NewFile rejects each typed-nil Reader.
- Keep tests in object/object_test.go.

## Acceptance
- [x] Regression cases committed to main.
- [x] Development plan, status, and log updated.
- [ ] gofmt and focused tests.
- [ ] Full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Hosted CI reaches a terminal result; remediate any evidenced failure.

## Status
Regression tests committed; execution validation pending.
