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
- [x] Orphan array-reference table-driven regressions cover wrong payload type, declared-length mismatch, negative offset, and out-of-range reference.
- [x] Existing grouped parser regressions continue to cover valid shared/overlapping ranges and cyclic references; no semantic change was made.
- [x] The table-driven test asserts Resolver is not called and parser state remains unchanged for every malformed orphan record.
- [x] Runtime validation and CI status are recorded honestly: local Go tools unavailable; Go CI `50481744707` and Runner Diagnostic `50481744610` failed with `steps=null`, so no test output is available.

## Completion
- Production behavior: existing direct validation retained; the expanded regressions close missing adversarial coverage without changing valid reference semantics.
- Regression source: committed (`377e486`).
- Runtime validation: pending.
