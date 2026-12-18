# Parser Coverage Increment 58 — Transitive overlapping slice views

Date: 2026-12-18

## Goal

Exercise the region-expansion path in `prepareTokenSliceClones` when multiple slice views overlap transitively: the second view extends the first region, and a third view extends the merged region again.

## Changes

- Strengthened the existing `TestCloneTokenValueMergesTransitiveOverlappingSliceRegions` in `parser/parser_test.go`; removed the redundant newly added test function.
- Covered both `[]any` and `[]byte` payload graphs.
- Asserted capacity preservation, expected shared offsets across all three views, mutation visibility inside the detached clone, and isolation from the original backing array.
- Review found the prior transitive-overlap case used a zero-capacity third view and then indexed beyond the second view's capacity. Replaced it with a valid 8-element backing array and a third view `backing[5:6:8]` (len=1, cap=3), so the third view genuinely extends the merged region a second time.
- No production code changes and no additional test files.

## Completion

- [x] Source and existing overlap tests reviewed.
- [x] Existing regression test strengthened in the module's existing test file.
- [x] Clone aliasing and source-isolation assertions included.
- [ ] Run Parser tests and collect a real coverprofile.
- [ ] Confirm impact on statement coverage and update the uncovered-branch inventory.

Validation is pending. CI runner allocation failures are infrastructure failures, not source test results. Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.
