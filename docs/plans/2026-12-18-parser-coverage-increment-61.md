# Parser Coverage Increment 61 — default maximum nesting depth

Date: 2026-12-18

## Goal

Cover the constructor fallback branch that replaces non-positive explicit maximum nesting depths with the safe default.

## Changes

- Added TestNewWithMaxDepthUsesDefaultForNonPositiveValues for zero and negative values.
- Added TestNewUsesDefaultMaxDepth to assert New selects the same default.
- Tests remain in parser/parser_test.go.
- No production code changes and no new test files.

## Completion

- [x] Inspect constructor defaulting behavior and existing test coverage.
- [x] Cover zero and representative negative maxDepth values.
- [x] Cover New's default constructor contract.
- [ ] Run Parser tests and collect a real coverprofile.
- [ ] Confirm coverage impact from the actual report.

Go test execution and coverage remain unverified. Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.
