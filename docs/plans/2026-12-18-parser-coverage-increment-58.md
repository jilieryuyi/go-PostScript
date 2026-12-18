# Parser Coverage Increment 58 — Transitive overlapping slice views

Date: 2026-12-18

## Goal

Exercise the region-expansion path in `prepareTokenSliceClones` when multiple slice views overlap transitively: the second view extends the first region, and a third view extends the merged region again.

## Changes

- Added `TestCloneTokenValueMergesTransitiveOverlappingViews` to the existing `parser/parser_test.go`.
- Covered both `[]any` and `[]byte` payload graphs.
- Asserted capacity preservation, expected shared offsets across all three views, mutation visibility inside the detached clone, and isolation from the original backing array.
- Review correction: the third full-slice expression uses a maximum bound of 8, preserving the intended capacity of 3 without exceeding the slice length/capacity.
- No production code changes and no additional test files.

## Completion

- [x] Source and existing overlap tests reviewed.
- [x] Regression test added to the module's existing test file.
- [x] Clone aliasing and source-isolation assertions included.
- [ ] Run Parser tests and collect a real coverprofile.
- [ ] Confirm impact on statement coverage and update the uncovered-branch inventory.

Validation is pending. CI runner allocation failures are infrastructure failures, not source test results. Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.
