# Increment 312 — Dictionary floating-point key boundaries

## Goal
Lock down dictionary real-key equality at IEEE-754 boundary values without expanding the test-file count.

## Audit
- Existing coverage rejects NaN and verifies +0/-0 replacement and lookup equivalence.
- Real-key equality uses Go float64 equality after validating the payload type.
- Missing focused coverage: positive/negative infinity as stable keys and adjacent representable finite values remaining distinct.

## Scope
- Add focused cases to existing `object/object_test.go`; do not create a new test file.
- Verify +Inf and -Inf can be independently inserted, retrieved, replaced, and deleted.
- Verify adjacent representable finite float64 values do not collide.
- Keep assertions on dictionary length, values, and insertion order.
- No production changes expected unless a regression exposes a defect.

## Checklist
- [x] Audit existing real-key tests and equality implementation.
- [x] Archive this incremental plan before implementation.
- [x] Add focused infinity-key coverage to `object/object_test.go`.
- [x] Add adjacent-float key distinction coverage to the same test file.
- [ ] Run gofmt, focused object tests, and `go test ./...`; execution is unavailable in this session, so validation remains unverified.
- [x] Inspect CI for test commit `a1bef220`: Go CI run `50360296639` and Runner Diagnostic run `50360296691` both failed before executing steps; their jobs returned empty `steps: []`. This is an infrastructure/startup failure with no test output, not evidence of a test failure.
- [x] Update `docs/DEVELOPMENT_PLAN.md`, `docs/DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.

## Validation
Tests should establish scalar float64 key equality semantics only. They must not imply cross-kind numeric equality or any conversion between IntegerKind and RealKind.
