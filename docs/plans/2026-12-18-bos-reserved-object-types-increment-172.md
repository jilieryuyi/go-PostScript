# BOS reserved object type diagnostics — Increment 172

Date: 2026-12-18
Branch: main

## Goal
Strengthen parser regression coverage for unsupported Binary Object Sequence (BOS) type codes without adding another test file or changing runtime behavior.

| ID | Work item | Status | Acceptance |
|---|---|---|---|
| P172-01 | Audit existing unsupported-type coverage | Completed | Existing coverage exercises type 7 only; add distinct reserved/unknown codes |
| P172-02 | Add unsupported type matrix | Completed (written) | Types 7, 8, 11, and 255 all produce their exact unsupported-type diagnostic |
| P172-03 | Assert error provenance and traversal isolation | Completed (written) | Exact source position retained; caller-owned path map unchanged |
| P172-04 | Keep tests colocated | Completed | Reuse parser/parser_test.go; no new test file |
| P172-05 | Archive plan, status, and log | Completed | Plan, roadmap, status, and development log committed |
| P172-06 | Run gofmt, focused Parser tests, full tests, race/vet, and coverage | Pending | Record only actual execution; CI runner failures do not block the next increment |

## Implementation record
- Added `TestBinaryObjectNodeRejectsReservedObjectTypes` in `parser/parser_test.go`.
- Exercises currently unsupported BOS object type codes 7, 8, 11, and 255 with opaque payload and maximal length metadata.
- Checks exact `SyntaxError.Message`, source position, and preservation of caller-owned recursion-path entries.
- No production code changes and no additional test file.
- Test commit: `7c9ac17de8cd5dd0d65a776f9fac807b2eca01e9`.

## Verification
Go execution is not available through the GitHub file-editing connector in this session. Formatting, focused/full tests, race/vet, and coverage remain unverified; no passing result is claimed.
