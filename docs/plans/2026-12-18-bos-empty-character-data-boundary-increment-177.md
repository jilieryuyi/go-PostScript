# BOS empty character objects and data-boundary integration — Increment 177

Date: 2026-12-18
Branch: main

## Goal
Verify that empty BOS strings with deliberately irrelevant offset fields do not disturb the following non-empty character-data reference, through Lexer decoding and Parser AST materialization.

| ID | Work item | Status | Acceptance |
|---|---|---|---|
| P177-01 | Audit empty string/name and data-boundary rules | Completed | Confirm zero-length names are reserved and invalid; test valid empty strings instead |
| P177-02 | Add end-to-end empty-string boundary fixture | Completed (written) | Two zero-length strings with UINT32_MAX value fields precede a one-byte name at character offset 24 |
| P177-03 | Exercise four BOS token variants | Completed (written) | Token types 128–131 |
| P177-04 | Assert AST values and kinds | Completed (written) | Empty String, empty String, LiteralName "z" |
| P177-05 | Keep module tests colocated | Completed | Reuse parser/parser_test.go and bosParserObject; no new test file |
| P177-06 | Archive plan and update tracking documents | In progress | Plan, roadmap, status, and log committed |
| P177-07 | Execute Go formatting/tests | Pending | Record only actual execution |

## Implementation
- Added `TestParseBOSEmptyCharacterObjectsAtDataBoundaryEndToEnd` in parser/parser_test.go.
- Uses two empty String records with UINT32_MAX in the unused value field, followed by a one-byte LiteralName referencing the first character-data byte.
- Runs the fixture through ParseSource for BOS variants 128–131.
- Asserts the AST preserves two empty strings and the following name `z`.
- During audit, confirmed zero-length Name records are reserved by the format and rejected by existing Lexer tests; the fixture deliberately avoids invalid empty-name records.
- No production code changes and no additional test files.
- Test commits: `4b05f2d6273933c5693eab7c9a7a14d6bf755559` (initial fixture), `4e33929e460b64e3cbe5587474687497fd4e4519` (corrected to valid zero-length string records).

## Verification
Go formatting and tests have not been executed in this environment. Do not claim test success until actual execution.
