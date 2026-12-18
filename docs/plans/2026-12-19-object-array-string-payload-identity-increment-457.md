# Increment 457 — Array snapshots preserve String payload identity

## Goal
Lock down the shallow-copy contract for runtime composite payloads stored in Array slots: array element slices are detached, but a *String pointer* stored in an Object remains the same reference across ArrayFrom, Values, and ExecutableValues.

## Scope
- Add one test to existing `object/object_test.go`; no new test file.
- Confirm ArrayFrom copies the Object slot slice but preserves the String pointer payload.
- Confirm Values and ExecutableValues return detached slot slices while preserving payload pointer identity.
- Mutating the referenced String through any snapshot's payload is visible through the original Array.
- Replacing an Object slot in a returned snapshot does not replace the Array's slot.
- String access restrictions remain attached to the shared String object and are not bypassed by snapshots.
- No production changes unless a concrete defect is demonstrated.

## Checklist
- [x] Inspect ArrayFrom, Values, ExecutableValues and existing snapshot tests.
- [x] Identify missing direct coverage for pointer-backed String payload identity in Array snapshots.
- [x] Archive incremental plan.
- [ ] Add grouped regression test to `object/object_test.go`.
- [ ] Run gofmt, focused object tests, and `go test ./...`; record actual outcomes.
- [ ] Inspect push CI and Runner Diagnostic; CI failure does not block progress.
- [ ] Update `docs/DEVELOPMENT_STATUS.md` and `docs/DEVELOPMENT_LOG.md`.

## Test organization
Keep the test beside existing Array snapshot and composite payload identity tests in `object/object_test.go`.

## Validation policy
Do not report tests as passing unless actually executed. Distinguish unavailable CI from a passing workflow.
