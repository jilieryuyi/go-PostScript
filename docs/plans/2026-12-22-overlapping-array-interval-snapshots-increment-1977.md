# Increment 1977 — Overlapping array interval snapshots

## Findings
- `runtimeArray` returns detached element snapshots for both Array payloads and direct Children-backed arrays/procedures.
- `putinterval` obtains the complete source snapshot before mutating the destination; `copy` does the same. Go's slice copy also supports overlapping regions.
- The implementation therefore already has the intended overlap-safe behavior, but the VM regression suite lacked explicit coverage for a source getinterval view that aliases its destination.

## Changes
- Add a `putinterval` regression where a [0,2) view of [1,2,3] is written at offset 1; expected result [1,1,2].
- Add a `copy` regression where a [1,3) view of [4,5,6] is copied to the same root; expected result [5,6,6].
- Keep both tests in the existing `TestProcedureArrayMutationAndCopyOperators`; no implementation change or new test file is needed.

## Progress
- [x] Audit runtimeArray snapshot and Array.PutRange overlap semantics.
- [x] Add overlapping getinterval-view regression for putinterval.
- [x] Add overlapping getinterval-view regression for copy.
- [x] Keep test additions grouped in vm/vm_test.go.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI.

## Validation
- Tests added but not executed locally; connected repository access does not provide a local Go runtime.
- Hosted CI runs #5416–#5419 were queued at last inspection; queued is not passing.
