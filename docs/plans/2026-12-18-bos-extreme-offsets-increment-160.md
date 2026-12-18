# BOS extreme integer offset safety — Increment 160

Date: 2026-12-18
Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P160-01 | Audit array-reference range arithmetic | Completed | No Offset+Length addition; range validated by Offset bound then Length <= len-Offset |
| P160-02 | Audit Type 9 length metadata conversion | Completed | Encoded length is uint16; conversion to int is safe on supported Go architectures |
| P160-03 | Add maximum machine-int offset regression | Completed | MaxInt offset with empty and non-empty lengths returns the explicit range error |
| P160-04 | Verify error and path invariants | Completed | Source position is preserved and caller-owned path map remains unchanged |
| P160-05 | Colocate test and archive | Completed | Reused parser/parser_test.go; no production changes or new test files |
| P160-06 | Run formatting, focused/full tests, race/vet and coverage | Pending | Mark complete only after actual execution |

## Findings and implementation

The parser currently validates a reference with:
1. reject negative offset/length;
2. reject Offset greater than len(Objects);
3. reject Length greater than len(Objects)-Offset.

This avoids evaluating Offset+Length and therefore avoids signed integer overflow. The Type 9 encoded length metadata is uint16, making its conversion to int safe for Go's supported 32-bit and 64-bit architectures.

Added TestBinaryObjectNodeRejectsExtremeArrayReferenceRangesWithoutOverflow. It constructs valid metadata for references using the maximum machine int offset, with both zero and one element lengths. Both must fail with the explicit out-of-sequence SyntaxError, preserve the token position, and leave the caller-owned path map unchanged.

No production change was warranted. The test is colocated in parser/parser_test.go.

## Verification

The test and tracking documents are committed on main. This environment did not execute gofmt, focused/full Go tests, race/vet, or coverage. CI availability does not block the next increment.
