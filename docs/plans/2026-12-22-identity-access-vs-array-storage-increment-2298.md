# Increment 2298 — Separate procedure identity permissions from Array backing storage

## Goal
Make the two independent relationships explicit and regression-tested:
- Array views created with the same procedure Identity share one monotonic access scope.
- Array views over the same backing slice can still have independent access scopes when they use distinct identities.

Identity membership must not imply backing-slice aliasing, and backing-slice aliasing must not imply shared permissions.

## Scope
- Add focused coverage to the existing `object/object_test.go`.
- Use two different backing slices with one Identity, then one backing slice with a distinct Identity.
- Verify permission propagation, rejected-write atomicity, storage alias visibility, and permission-domain isolation.
- Avoid production changes unless a concrete defect is reproduced.

## Acceptance
- [x] Same Identity across distinct backing slices shares ReadOnly and NoAccess restrictions.
- [x] Same Identity does not merge or alias the supplied backing slices.
- [x] Distinct Identity over the same backing slice retains independent ReadWrite access.
- [x] Writes through the independent view remain visible through shared storage without widening the restricted identity.
- [x] Keep the test in existing `object/object_test.go`; add no test file.
- [ ] Run focused and full Go tests locally.
- [x] Ignore CI results as requested.

## Progress
- Regression test committed to `main`: `0511fad996ad27f0124e4c88a8f5bde82de284dc`.
- Static inspection indicates the current implementation correctly stores access scope on Identity and storage on each Array's `values` slice; no production change is currently justified.
- Go execution remains pending in a local Go environment.
