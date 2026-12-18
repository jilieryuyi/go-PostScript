# BOS invalid reference validation priority — Increment 171

Date: 2026-12-18
Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P171-01 | Review existing range-before-cycle/depth coverage | Completed | Identify missing negative-offset case under an already-marked cycle and excessive depth |
| P171-02 | Add negative offset + cycle + depth regression | Completed | Negative-reference diagnostic wins before cycle/depth shortcuts |
| P171-03 | Verify metadata priority for negative length | Completed | Since BOS Length is uint16, a negative Go reference length cannot match it; metadata mismatch is correctly asserted first |
| P171-04 | Verify error position and caller path preservation | Completed | Original source position retained; preexisting path entries unchanged |
| P171-05 | Keep test colocated | Completed | parser/parser_test.go only |
| P171-06 | Archive plan and development status | Pending | Commit both records |
| P171-07 | Execute Go formatting/tests/coverage | Pending | Go execution unavailable through GitHub file operations |

## Regression detail

Added `TestBinaryObjectNodeRejectsNegativeRangesBeforeCycleAndDepthShortcuts`.
The test invokes an array record already marked in the reference path at depth 99 with maxDepth 1. A negative offset must be rejected by range validation before the cycle or depth shortcuts. The negative-length case documents an important representation constraint: the BOS object's Length is uint16, so it cannot represent -1; the payload/metadata consistency check therefore correctly fires before negative range validation.

Both cases assert source position and preservation of caller-owned path entries.

No production changes and no new test files.

## Verification

Final test content commit: 04a59de0763f1917b3ae40e0a24d1e101ceaada9.
An initial draft was immediately corrected in a follow-up commit before archiving; the plan and status refer to the corrected test.
gofmt, focused/full tests, race/vet and coverage remain unexecuted. No test pass or 100% coverage claim is made.
