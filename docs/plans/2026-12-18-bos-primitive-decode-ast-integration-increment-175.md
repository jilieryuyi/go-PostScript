# BOS primitive decode-to-AST integration — Increment 175

Date: 2026-12-18
Branch: main

## Goal
Add a byte-level integration test that verifies BOS primitive object records retain their intended values and token kinds across the real Lexer -> BinaryObjectSequence -> Parser AST path.

| ID | Work item | Status | Acceptance |
|---|---|---|---|
| P175-01 | Audit existing lexer and parser BOS coverage | Completed | Existing suites cover decoder and AST dispatch separately; byte-level combined primitive coverage is limited |
| P175-02 | Add end-to-end primitive BOS fixture | Completed (written) | One real BOS byte stream includes null, signed integer, fixed-point real, boolean, and mark |
| P175-03 | Assert decoded object table and AST values | Completed (written) | Validate BOS token, five decoded objects, root array, child kinds and exact values |
| P175-04 | Keep tests colocated | Completed | Reuse parser/parser_test.go; no additional test file |
| P175-05 | Archive plan and update roadmap/status/log | Completed | Plan, roadmap, status, and development log committed |
| P175-06 | Run Go formatting and tests | Pending | Record only actual execution; CI availability does not block next work |

## Implementation
- Added `TestParseBOSDecodedPrimitiveObjectsEndToEnd` to `parser/parser_test.go`.
- The fixture contains five object records: null, integer -7, fixed-point real 6/2² = 1.5, boolean true, and mark.
- The test lexes actual BOS bytes, checks the decoded `BinaryObjectSequence`, parses the same tokens, then checks AST root shape, child count, token kinds, and exact values.
- No production code changes and no new test files.
- Test commit: `ed746ea40707668e5f3996d7d53c05da93e1ee7b`.

## Verification
The GitHub editing connector does not execute Go commands. gofmt, focused Parser tests, full tests, race/vet and coverage remain unverified; no pass is claimed.
