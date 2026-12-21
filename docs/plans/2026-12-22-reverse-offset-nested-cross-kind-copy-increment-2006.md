# Increment 2006 — Reverse-offset nested cross-kind overlap copy

## Scope
Cover the overlap orientation complementary to Increment 2005: the Array source window starts one slot after the nested Procedure destination window, sharing the same Procedure identity.

## Acceptance criteria
- Copy reads a stable source snapshot before overlapping writes.
- Parent Procedure storage becomes [10, 30, 40, 50, 50].
- An independent sibling Array alias sees [30, 40, 50].
- The exact nested Procedure destination view remains the copy result.
- Reuse vm/vm_test.go; avoid extra test files and unnecessary production changes.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race
- [ ] Configured Fuzz targets
- [ ] Vet and coverage
- [ ] Hosted CI terminal result for final source SHA

## Status
Implemented; validation pending. Local Go execution is unavailable in this workflow.
