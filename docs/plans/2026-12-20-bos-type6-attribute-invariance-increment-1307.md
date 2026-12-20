# Increment 1307 — BOS Type 6 attribute invariance

- Date: 2026-12-20
- Branch: main
- Workstream: PS-002 — Resolver and name semantics
- Status: implementation committed; validation pending

## Scope
Lock down the distinct semantics of BOS Type 6 immediately evaluated names. Type 3 literal/executable attributes must not accidentally leak into Type 6 AST classification.

## Tasks
- [x] Extend the existing resolved-name test table with Type 6 Resolver-hit cases.
- [x] Cover EncodedSystemName.Literal=false and true.
- [x] Cover BinaryObject.Executable=false and true.
- [x] Assert Type 6 always produces ImmediatelyEvaluatedName and Executable=false.
- [x] Keep tests grouped in parser/parser_test.go; do not create a new test file.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and lexer/parser coverage.
- [ ] Confirm GitHub Actions execution and repair demonstrated failures.

## Validation honesty
No local Go execution is available through the repository connector. No tests or coverage are marked passed until an actual runner executes them.

## Acceptance criteria
- Both Type 6 attribute combinations resolve the canonical name.
- Both retain ImmediatelyEvaluatedName.
- Both remain non-executable regardless of Literal metadata or the BOS Executable bit.
