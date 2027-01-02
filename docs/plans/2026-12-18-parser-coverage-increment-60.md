# Parser Coverage Increment 60 — shared []any identity across tokens and BOS

Date: 2026-12-18

## Goal

Verify that NewWithMaxDepth clones a single mutable []any backing region once across separate token payloads, including a nested BinaryObjectSequence object payload.

## Changes

- Added TestNewPreservesSharedAnySliceIdentityAcrossBinarySequenceTokens to parser/parser_test.go.
- The test uses the same []any view as a top-level token payload and as a BOS object payload in another token.
- It verifies the shared cloned backing identity, preserved len/cap, cross-token writes, capacity-tail aliasing, and isolation from caller mutations.
- No production code changes and no new test files.

## Completion

- [x] Inspect NewWithMaxDepth graph-wide clone preparation and existing cross-token overlap tests.
- [x] Add a focused cross-token []any/BOS identity regression test.
- [x] Verify source isolation and aliasing assertions are included.
- [ ] Run Parser tests and collect a real coverprofile.
- [ ] Confirm coverage impact from the actual report.

Go test execution and coverage remain unverified. Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.
