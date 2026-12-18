# Increment 294 — operator registry and systemdict consistency

## Goal
Make the operator registry's zero value safe for registration and verify that dictionary initialization publishes an exact, deterministic snapshot of the registry into systemdict.

## Audit
- `OperatorRegistry.Register` writes directly to the internal map. A zero-value `OperatorRegistry` has a nil map, so registration currently panics despite the public constructor not being required by Go's zero-value convention.
- `Names` already sorts names, and `InitializeDictionaries` materializes each registered name as an `OperatorKind` entry in systemdict.
- Existing tests verify a few standard operators but do not prove full registry/systemdict parity.

## Scope
- Lazily allocate the internal map in `Register` after validating name and implementation.
- Keep duplicate registration rejection unchanged.
- Add tests for zero-value registry registration, duplicate behavior, and complete systemdict snapshot parity with all registry names.
- Verify that a registry operator added after initialization does not mutate an already-created systemdict snapshot; a newly initialized context should include it.
- Keep tests in existing `vm/vm_test.go`; no new test file and no object-module changes.

## Checklist
- [x] Inspect registry and dictionary initialization implementations.
- [x] Archive this incremental plan before implementation.
- [x] Make zero-value `OperatorRegistry.Register` safe by lazily allocating its map.
- [x] Add registry zero-value and systemdict parity/snapshot tests in existing `vm/vm_test.go`.
- [ ] Run gofmt and focused registry/initialization tests when a Go runner is available.
- [ ] Run `go test ./...` when a Go runner is available.
- [x] Inspect push workflow outcomes for the test commit; no workflow run was returned.
- [x] Update development plan, status, and log.

## Validation policy
Do not claim tests or formatting passed without execution evidence. CI failures caused by runner setup do not block subsequent increments.


## Implementation record
- `OperatorRegistry.Register` now lazily initializes the operator map, making the exported registry type's zero value usable.
- Duplicate-name rejection and validation of empty names/nil implementations remain unchanged.
- Added `TestOperatorRegistryZeroValueAndSystemDictionarySnapshotConsistency` to existing `vm/vm_test.go`.
- The test checks zero-value registration/execution/duplicate rejection, full registry-to-systemdict parity, and snapshot behavior when the registry is extended after initialization.
- Production commit: `2c6bd6ec000e16bd7c5ad100343861038dd46136`.
- Test commit: `ffd98f9613e451f89eace33518214d33699ebb07`.

## Validation record
- Go formatting and test execution are unavailable in this workflow; gofmt, focused tests, and `go test ./...` remain unverified.
- No push-triggered workflow run was returned for the test commit. Do not mark tests or formatting as passed.
