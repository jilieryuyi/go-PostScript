# Increment 2096 — concurrent Close flushes shared endpoint once

## Scope
Extend concurrent close lifecycle coverage to a shared ReadWrite endpoint that implements both Flush and Close.

## Changes
- Add a focused test to the existing `vm/vm_test.go` using `vmSharedFlushReadWriteEndpoint`.
- Launch concurrent `File.Close` calls and assert exactly one Flush and one Close, no input draining or writes, successful callers, and terminal closed state.
- Reuse the existing fixture and test file; no new test file or production change unless a defect is exposed.

## Validation
- [x] Plan archived before implementation.
- [ ] Run focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair evidenced failures; queued runs do not block development.

## Status
Plan recorded; implementation and validation pending.
