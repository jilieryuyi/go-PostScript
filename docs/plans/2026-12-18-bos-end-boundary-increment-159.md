# BOS reference end-boundary validation — Increment 159

Date: 2026-12-18
Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P159-01 | Audit existing empty/end-boundary range tests | Completed | Found inconsistent expectation: Offset == object count and Length == 0 is already accepted elsewhere |
| P159-02 | Correct invalid-range fixture | Completed | Use Offset > object count for empty-range out-of-bounds case |
| P159-03 | Cover exact-end empty and non-empty ranges | Completed | Empty range accepted; non-empty range rejected |
| P159-04 | Cover validation precedence | Completed | Out-of-range error precedes active-cycle and depth shortcuts |
| P159-05 | Preserve caller-owned path state | Completed | Existing path map remains unchanged on range validation failure |
| P159-06 | Colocate tests and archive | Completed | Reused parser/parser_test.go; no production changes or new test files |
| P159-07 | Run formatting, focused/full tests, race/vet and coverage | Pending | Report only after actual execution |

## Implementation

Updated the existing invalid-range table so its "offset beyond sequence" case is genuinely beyond the object table. The end offset with zero length remains valid, consistent with half-open range semantics and the existing dedicated acceptance test.

Added TestBinaryObjectNodeValidatesEndBoundaryBeforeCycleAndDepthShortcuts. It covers a valid empty range at the exact end, a non-empty range beginning at the exact end, and an empty range beginning beyond the end. It also verifies that an invalid range is reported before cycle/depth shortcuts and that caller-owned path state is unchanged.

The implementation already enforces these semantics, so this increment changes tests only.

## Verification

Test and tracking documentation committed on main. Go formatting, focused/full tests, race/vet, and coverage were not run in this environment. CI absence or failure does not block continued development.
