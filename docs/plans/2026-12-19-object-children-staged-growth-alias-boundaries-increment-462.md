# Increment 462 — Structural Children staged growth and alias boundaries

## Goal
Cover the transition from shared in-capacity appends to independent backing storage when one copied Children slice later grows beyond capacity.

## Existing coverage reviewed
`TestDictionaryCopyFromCompositeChildrenAppendBoundaries` already covers direct append within spare capacity and direct append beyond capacity. This increment targets the missing staged sequence: first consume shared spare capacity, then force one header to reallocate, and verify the other header remains attached to the old backing array.

## Scope
- Add one subtest to the existing Dictionary composite Children append-boundary test in `object/object_test.go`.
- Copy a structural Children slice with spare capacity through Dictionary.CopyFrom.
- Append through one header within shared capacity and observe the slot through the other.
- Append again beyond capacity through one header; verify it detaches.
- Verify later writes on each side are isolated, and the old backing array retains its expected values.
- No production changes unless a concrete defect is demonstrated.

## Checklist
- [x] Recheck remote main and inspect existing Children append boundary tests.
- [x] Confirm staged shared-capacity-then-reallocation sequence is not already covered.
- [x] Archive this incremental plan before implementation.
- [ ] Add staged-growth subtest to `object/object_test.go`.
- [ ] Run gofmt, focused object tests, and `go test ./...`; record actual outcomes.
- [ ] Inspect push CI; CI failure does not block progress.
- [ ] Update `docs/DEVELOPMENT_STATUS.md` and `docs/DEVELOPMENT_LOG.md`.

## Validation policy
Never claim test success without execution. Record unavailable CI separately from passing CI.
