# Increment 1543 — directed rounding boundary matrix

- Branch: `main`
- Status: **IMPLEMENTED — HOSTED CI PENDING**
- Scope: PostScript `ceiling`, `floor`, `round`, and `truncate` behavior around positive and negative integer boundaries.

## Work
- [x] Add table-driven positive/negative fractional and integral boundary cases in existing `vm/vm_test.go`.
- [x] Assert exact numeric result, real result type, signed-zero behavior, and stack depth.
- [x] Keep all related tests in the existing VM test file.
- [ ] Hosted CI acceptance and follow-up on prior CI anomalies.

## Conformance note
This is a targeted boundary matrix, not a complete PLRM conformance claim.
