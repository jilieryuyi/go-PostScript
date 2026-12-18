# Increment 458 — Array snapshots and structural Children sharing

## Goal
Document and test the shallow Object-copy contract for structural composites stored in runtime Arrays: the returned Object slot slice is detached, while each copied Object.Children slice continues to reference the same child storage.

## Scope
- Add one grouped test to `object/object_test.go`; no new test file.
- Exercise both `Values` and `ExecutableValues`.
- Mutating a child through a snapshot must be visible through the Array.
- Replacing an Object slot in a snapshot must not replace the Array's slot.
- Replacing a child element through a snapshot must be visible through the Array's structural Children storage.
- Verify Array access restrictions govern snapshot creation, without cascading into structural child Objects.
- No production changes unless a concrete defect is demonstrated.

## Checklist
- [x] Inspect Array snapshot implementations and existing Dictionary shallow-snapshot contract test.
- [x] Identify missing direct coverage for structural Children payloads in Array snapshots.
- [x] Archive incremental plan.
- [ ] Add grouped regression test to `object/object_test.go`.
- [ ] Run gofmt, focused object tests, and `go test ./...`; record actual outcomes.
- [ ] Inspect push CI and Runner Diagnostic; CI failure does not block progress.
- [ ] Update `docs/DEVELOPMENT_STATUS.md` and `docs/DEVELOPMENT_LOG.md`.

## Test organization
Place the regression test beside existing Array snapshot tests in `object/object_test.go`.

## Validation policy
Do not report tests as passing unless actually executed. Distinguish unavailable CI from a passing workflow.
