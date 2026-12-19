# Increment 910 — Harden orphan BOS array-reference validation

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Complete adversarial coverage for array-reference records that are present in the BOS object table but are not reachable from the top-level array. These records must be rejected before any Resolver callback.

## Scope
- Cover malformed reference payload types.
- Cover disagreement between the record's declared length and the BinaryArrayReference length.
- Cover negative offsets, negative lengths, and out-of-range references.
- Preserve acceptance of valid overlapping/shared ranges and existing cycle semantics.
- Keep tests grouped in parser/parser_test.go; do not create a new test file.
- Update the incremental plan and DEVELOPMENT_STATUS.md.

## Acceptance
- [x] Plan archived before implementation.
- [ ] Orphan array-reference validation cases are covered by grouped table-driven tests.
- [ ] Valid overlapping/shared references remain accepted.
- [ ] Resolver is not called for any malformed orphan record.
- [ ] Runtime validation and CI status are recorded honestly.

## Completion
- Production behavior: existing direct validation retained; no behavior change unless tests reveal a defect.
- Regression source: pending.
- Runtime validation: pending.
