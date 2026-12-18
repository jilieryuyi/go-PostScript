# Parser Coverage Increment 63 — binary object length metadata guards

Date: 2026-12-18

## Goal

Cover binaryObjectNode validation branches that reject inconsistent or invalid per-object length metadata.

## Changes

- Added TestParseBinaryObjectSequenceRejectsInvalidObjectLengthMetadata in parser/parser_test.go.
- Cases cover null and mark nonzero lengths, integer nonzero length, real fixed-point scale above 31, name/string byte-length mismatches, missing encoded-name sentinel, and boolean nonzero length.
- Each case asserts a parser SyntaxError.
- No production code changes and no new test files.

## Completion

- [x] Audit binaryObjectNode length-metadata validation branches against existing tests.
- [x] Add focused table-driven rejection cases for the previously unrepresented metadata guards.
- [ ] Run Parser tests and collect a real coverprofile.
- [ ] Confirm coverage impact from the actual report.

Go test execution and coverage remain unverified. Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.
