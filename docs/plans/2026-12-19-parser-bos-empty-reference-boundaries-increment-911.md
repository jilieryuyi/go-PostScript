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
- [ ] Empty references at valid insertion boundaries are accepted.
- [ ] Empty reference beyond the object-table boundary is rejected.
- [ ] Existing reference/depth semantics remain unchanged.
- [ ] Runtime validation and CI status recorded honestly.

## Completion
- Production behavior: expected to require no change; verify via regression coverage.
- Regression source: pending.
- Runtime validation: pending.
