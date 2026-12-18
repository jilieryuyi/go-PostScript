# Increment 322 — Dictionary real-key NaN payload coverage

## Goal
Strengthen the dictionary real-key contract for distinct IEEE 754 NaN bit patterns. Every NaN payload/sign variant must be rejected consistently by Put, Get, and Delete; CopyFrom must reject malformed source entries without partially mutating the destination.

## Audit
- Existing coverage rejects a canonical NaN in Put/Get/Delete.
- Existing CopyFrom coverage injects one malformed NaN key and checks destination atomicity.
- Existing tests cover signed-zero equivalence, infinities, and adjacent representable finite floats.
- Missing focused coverage: multiple quiet/signaling and positive/negative NaN encodings exercised through the same public dictionary operations and CopyFrom atomicity.

## Scope
- Extend existing `object/object_test.go`; do not create another test file.
- Use `math.Float64frombits` to construct distinct NaN encodings, including both signs and quiet/signaling payload forms.
- For every encoding, assert Put, Get, and Delete reject the key.
- Inject each malformed key into a source dictionary and assert CopyFrom rejects it while preserving the destination's entries, order, length, and value.
- No production changes unless the new regression test exposes a real defect.

## Checklist
- [x] Audit existing real-key, NaN, infinity, signed-zero, adjacent-float, and CopyFrom tests.
- [x] Add table-driven NaN payload/sign coverage to existing `object/object_test.go` (five distinct encodings; Put/Get/Delete rejection and CopyFrom atomicity).
- [ ] Run gofmt, focused object tests, and `go test ./...`; not executed, runtime validation remains unverified.
- [x] Archive implementation outcome in development status and log.
- [x] Runtime validation remains unverified; no local Go execution was available in this session.

## Validation
Distinct NaN bit patterns must all fail before mutation. CopyFrom failure must leave destination entries byte-for-byte equivalent at the object/value level, with the same insertion order, length, and capacity.
