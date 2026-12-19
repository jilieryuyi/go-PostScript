# Increment 731 — unterminated composite boundary matrix

**Date:** 2026-12-19  
**Branch:** main  
**Status:** Test implementation committed; runtime validation pending.

## Context
Existing EOF coverage exercises a deeply mixed Array-root unwind and empty composite openers, but does not provide a compact per-kind matrix where each composite has already consumed a valid child before EOF.

## Scope
- Cover Array, Procedure, and Dictionary roots with one valid child and no closing delimiter.
- For each root, test both an explicit lexer EOF token and a stream with EOF removed.
- Assert kind-specific error message, exact boundary position, rollback to the outer opener, zero residual depth, and stable cached error.
- Keep all tests in parser/parser_test.go; no production changes absent a reproduced defect.

## Completion checklist
- [x] Plan recorded before implementation.
- [x] Table-driven test added to existing Parser test file.
- [x] No new test file or production changes.
- [ ] gofmt and focused test executed.
- [ ] go test ./parser and go test ./... executed.
- [ ] race, fuzz, vet, and coverage executed.
- [ ] CI reviewed independently.

## Validation
GitHub repository operations do not execute Go code. Runtime validation is pending; no pass or coverage percentage is claimed.
