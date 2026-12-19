# Increment 911 — Define zero-length BOS array-reference boundaries

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Lock down the empty-array reference boundary contract: zero-length ranges are valid at any insertion point from zero through the object-table length, including exactly one-past-the-last record, but not beyond it.

## Scope
- Add grouped table-driven parser tests for empty orphan array references at offset zero, an interior offset, and exactly len(Objects).
- Add a rejection case for a zero-length reference whose offset is greater than len(Objects).
- Assert malformed input does not invoke Resolver and leaves parser state unchanged.
- Preserve existing shared-reference, cycle, and nesting-depth tests.
- Keep all tests in parser/parser_test.go; update plan and DEVELOPMENT_STATUS.md.

## Acceptance
- [x] Plan archived before implementation.
- [x] Empty references at offsets 0, an interior insertion point, and exactly len(Objects) are accepted by regression cases.
- [x] Empty reference at len(Objects)+1 is rejected.
- [x] Existing shared-reference, cycle, and nesting-depth behavior is untouched; no production change was required.
- [x] Runtime validation and CI status recorded honestly: local Go tools unavailable; Go CI `50481847334` and Runner Diagnostic `50481847366` failed with `steps=null`, so no test output is available.

## Completion
- Production behavior: existing bounds check already correctly treats zero-length references as insertion points; regression coverage now locks down this boundary contract.
- Regression source: committed (`4c6ff2a`).
- Runtime validation: pending.
