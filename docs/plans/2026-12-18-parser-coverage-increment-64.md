# Parser Coverage Increment 64 — consolidate BOS metadata assertions

Date: 2026-12-18

## Goal

Remove redundant coverage introduced by Increment 63 and strengthen the pre-existing focused unit test.

## Changes

- Removed TestParseBinaryObjectSequenceRejectsInvalidObjectLengthMetadata because its cases duplicated TestBinaryObjectNodeRejectsInvalidLengthMetadata.
- Enhanced the existing TestBinaryObjectNodeRejectsInvalidLengthMetadata table with expected SyntaxError messages for all nine metadata guards.
- Kept tests grouped in parser/parser_test.go. No production code changes and no new test files.

## Completion

- [x] Compare Increment 63 cases against existing Parser tests.
- [x] Remove the duplicate test function.
- [x] Strengthen the existing table with exact expected error messages.
- [ ] Run Parser tests and collect a real coverprofile.
- [ ] Confirm coverage impact from the actual report.

This increment is a test-quality correction, not a claimed coverage increase. Go test execution and coverage remain unverified; Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.
