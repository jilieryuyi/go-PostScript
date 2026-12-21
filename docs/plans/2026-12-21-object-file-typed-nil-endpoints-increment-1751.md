# Increment 1751 — Validate typed-nil File endpoints

## Goal
Prevent nil-able typed I/O endpoint values hidden inside Go interfaces from passing NewFile validation and causing delayed panics.

## Implementation
- Add a reflection-based nil-interface helper limited to nil-able kinds.
- Reject typed-nil required Reader and Writer values using the existing constructor errors.
- Normalize an optional typed-nil Closer to nil.

## Tests
- Add typed-nil Reader and Writer rejection cases.
- Add typed-nil optional Closer normalization and Close safety case.
- Keep all cases in object/object_test.go.

## Acceptance
- [x] Implementation and regression tests committed to main.
- [x] Development plan, status, and log updated.
- [ ] gofmt and focused tests.
- [ ] Full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Hosted CI reaches a terminal result; remediate any evidenced failure.

## Status
Implementation committed; execution validation pending.
