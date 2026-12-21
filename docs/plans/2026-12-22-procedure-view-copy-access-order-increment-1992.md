# Increment 1992 — Procedure view copy access ordering

## Audit
The VM `copy` operator handles Procedure and Array destinations through `runtimeArray`. Destination write access is checked before source readability for array-like copies. Successful view writes should update shared parent storage and return the supplied destination object.

## Regression coverage
- A ReadOnly Procedure interval destination paired with a NoAccess Procedure source reports the destination write-access error first.
- Failed copy preserves the entire operand stack and destination backing children.
- A ReadOnly Procedure source copies into a writable Procedure interval view.
- Successful copy returns the exact destination view and updates the parent Procedure children.
- All tests are in `vm/vm_test.go`; no production change or new test file.

## Progress
- [x] Audit copy access ordering and alias result.
- [x] Add failure atomicity and successful view-write tests.
- [x] Update development plan, status, and log.
- [ ] Local gofmt, focused/full tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Hosted CI terminal result for source SHA `2df3e9eca2a59b26271ffb4df9a5baff60d9adc9`.

## Validation
No local Go validation was executed. Hosted CI is pending; no pass is claimed.
