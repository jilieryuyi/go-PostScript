# Increment 2338 — NewFile shared endpoint identity comparison audit

## Goal
Lock down NewFile's conservative shared-endpoint detection across pointer, comparable value, and uncomparable value endpoint implementations.

## Scope
- Audit sameFileEndpoint and NewFile validation/ownership behavior.
- Reuse object/object_test.go; add one grouped test and only the minimal endpoint fixtures needed.
- Cover equal comparable value endpoints, distinct comparable values, and uncomparable value endpoints without panics.
- Preserve existing pointer-identity and shared stream behavior tests; do not duplicate them.
- Make no production change unless the audit or regression exposes a concrete defect.

## Acceptance
- [ ] Add grouped identity comparison coverage to object/object_test.go.
- [ ] Run focused tests and object package tests.
- [ ] Run go test ./... -count=1 -v -timeout 10s.
- [x] Ignore CI results and record local validation separately.

## Initial status
- [x] Audited sameFileEndpoint: pointer endpoints use pointer identity, comparable value endpoints use interface equality, and uncomparable value endpoints conservatively return false.
- [x] Audited NewFile access-mode validation and typed-nil endpoint normalization; existing tests already cover invalid access/endpoints and typed-nil writer kinds.
- [x] Add TestNewFileSharedEndpointIdentityComparison with equal comparable, distinct comparable, and uncomparable value subtests in object/object_test.go; reuse no extra test files.
- [ ] Run focused tests and object package tests when a local Go execution environment is available.
- Status: regression implementation complete; runtime verification pending.
