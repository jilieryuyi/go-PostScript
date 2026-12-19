# Increment 861 — Nested BOS system-name resolution through Parser

Date: 2026-12-19  
Branch: `main`  
Status: **Plan archived; implementation in progress; runtime validation pending**

## Goal
Strengthen the end-to-end resolver integration test so resolved Type 3 and Type 6 names are materialized correctly when their records are reached through a nested BOS array reference, rather than only as direct top-level records.

## Plan
- [x] Archive this plan before implementation.
- [ ] Extend the existing resolver integration test in `parser/parser_test.go`; do not add a new test function or file.
- [ ] Change the BOS root to reference a nested array containing the existing four name records.
- [ ] Assert the extra array layer and all resolved/unresolved name semantics remain intact.
- [ ] Update cumulative development plan, status, and development log.
- [ ] Run formatting and tests if a repository execution environment is available; report honestly.

## Acceptance
- Existing resolver callback order and Type 3/Type 6 semantics remain covered.
- All four names are reached through a Type 9 BOS array reference.
- Test remains in the existing Parser test file and function.
- Runtime validation is not overstated.
