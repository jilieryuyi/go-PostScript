# Increment 1975 — Correct procedure get/put access enforcement

## Findings
- The Procedure branch of `get` incorrectly called `requireProcedureWritable`, making readable readonly procedures fail reads.
- The Procedure branch of `put` did not explicitly call `requireProcedureWritable`. For a direct Children-backed procedure, runtimeArray returns a snapshot and the subsequent direct Children write could bypass Identity restrictions.
- Existing grouped procedure permission tests already exercise readonly reads and rejected readonly writes; align implementation with the established read/write permission helpers.

## Changes
- `get` now explicitly requires a readable, well-formed procedure.
- `put` now requires a writable, well-formed procedure before index parsing or mutation.
- Keep all tests in the existing `vm/vm_test.go`; no new test file is needed because the existing procedure permission matrix covers both regressions and stack/content atomicity.

## Progress
- [x] Audit get/put procedure permission paths.
- [x] Correct get to use requireProcedureReadable.
- [x] Enforce requireProcedureWritable in put before mutation.
- [x] Confirm existing grouped permission regression tests cover readonly get and put behavior.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI.

## Validation
- Local Go execution is not available through the connected GitHub repository interface; no local pass is claimed.
- Hosted Go CI remains queued for prior commits. This commit will trigger a new run; queued is not passing.
