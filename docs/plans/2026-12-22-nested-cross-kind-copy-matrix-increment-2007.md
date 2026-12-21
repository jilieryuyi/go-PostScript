# Increment 2007 — Nested cross-kind copy offset/length matrix

## Scope
Expand nested Array-to-Procedure alias copy coverage beyond one-element shifts and a single copy length.

## Matrix
- Left-overlapping windows with short and long lengths.
- Right-overlapping windows with short and long lengths.
- Identical source/destination windows.
- Disjoint source-before-destination and source-after-destination windows.
- Single-element copy.

## Acceptance criteria
- Expected parent Procedure values are computed using a pre-copy source snapshot.
- Every parent element is checked, including untouched prefixes and suffixes.
- The exact nested Procedure destination view remains the copy result.
- Reuse vm/vm_test.go; do not create a separate test file or change production code without a demonstrated defect.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race
- [ ] Configured Fuzz targets
- [ ] Vet and coverage
- [ ] Hosted CI terminal result for final source SHA

## Status
Implemented; validation pending. Local Go execution is unavailable in this workflow.
