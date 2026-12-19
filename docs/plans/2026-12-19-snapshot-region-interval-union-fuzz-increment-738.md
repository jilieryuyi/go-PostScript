# Increment 738 — fuzzed snapshot region interval unions

**Date:** 2026-12-19  
**Branch:** main  
**Status:** Fuzz target and plan/status archives committed; runtime validation pending.

## Audit findings
- Increment 736 replaced linear scans with predecessor binary searches over sorted slice-region tables.
- Increment 737 added a deterministic ordering/non-overlap invariant check.
- Existing tests cover many fixed overlap, adjacency, containment, and graph-sharing cases; a generated interval-union property check adds breadth without fragmenting tests.
- The region discovery contract merges strictly overlapping capacity intervals, preserves adjacent intervals as separate regions, and ignores view length when determining backing-capacity coverage.

## Scope
Add FuzzPrepareTokenSliceCloneRegionsMatchIntervalUnion to the existing parser/parser_test.go:
- Generate bounded slice views with arbitrary starts, lengths, and capacities over shared backing arrays.
- Feed the views through all three supported mutable payload families: []any, []byte, and []lexer.BinaryObject.
- Independently compute the sorted interval union, merging overlap but not adjacency.
- Assert exact relative region boundaries and total merged capacity for each family.

No production change and no new test file.

## Completion checklist
- [x] Add bounded deterministic fuzz seeds for nested, overlapping, adjacent, and disjoint views.
- [x] Add one grouped fuzz target in parser/parser_test.go.
- [x] Compare exact region boundaries and capacity totals for all three mutable slice families.
- [x] Keep tests grouped in the existing Parser module test file.
- [x] Append the increment to DEVELOPMENT_PLAN.md and DEVELOPMENT_STATUS.md.
- [ ] Run gofmt, fuzz seed execution, focused fuzzing, go test ./parser, full tests, race, vet, and coverage.
- [ ] Review CI result independently; CI failure does not block subsequent independent development.

## Validation
The GitHub connector can commit source files but does not execute Go commands. Formatting, compilation, fuzzing, and test execution have not been performed in this session. No test pass or coverage claim is made.


## CI follow-up
- Go CI #2559 and #2560 failed for the two Parser test commits; Runner Diagnostic #2173 and #2174 also failed.
- The jobs exposed no steps and no log URLs. The failure cause is unknown and is not attributed to the code.
- Formatting, compilation, fuzz execution, and Go test suites remain unverified; no pass is claimed.
