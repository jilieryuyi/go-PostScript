# Increment 2095 — concurrent File.Close idempotence

## Scope
Verify that concurrent Close calls serialize the terminal file lifecycle and invoke the underlying host closer at most once.

## Changes
- Add one focused VM-package regression to the existing `vm/vm_test.go` using the existing `vmCountingCloser`.
- Launch concurrent `File.Close` calls against one file and assert every call succeeds, the file is terminally closed, and the host closer is invoked exactly once.
- Reuse the existing test file and imports; no new test file and no production change unless a race or duplicate close is demonstrated.

## Validation
- [x] Plan archived before implementation.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair any evidenced failures; queued runs do not block continued development.

## Status
Plan recorded; implementation and validation pending.
