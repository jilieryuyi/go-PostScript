# Increment 732 — top-level partial Program atomicity

**Date:** 2026-12-19  
**Branch:** main  
**Status:** Test implementation committed; runtime validation pending.

## Context
The existing top-level failure test verifies a scalar prefix followed by an illegal token. Parser coverage also thoroughly exercises nested composite rollback and direct caller recovery. This increment extends the top-level atomicity contract to successful composite roots and mixed composite prefixes before a later top-level failure.

## Scope
- Cover Array, Procedure, Dictionary, and mixed-composite prefixes followed by a top-level Illegal token.
- Ensure Parse returns no partial Program even after one or more roots were parsed successfully.
- Verify the error points at the later Illegal token, the cursor remains on that token, and composite depth is restored.
- Verify repeated Parse returns the same cached failure and does not mutate state.
- Keep tests in parser/parser_test.go; no production changes unless a reproducible defect is found.

## Completion checklist
- [x] Plan recorded before implementation.
- [x] Table-driven regression test added to existing Parser test file.
- [x] No new test file or production changes.
- [ ] gofmt and focused test executed.
- [ ] go test ./parser and go test ./... executed.
- [ ] race, fuzz, vet, and coverage executed.
- [ ] CI reviewed independently.

## Validation
Repository API edits do not execute Go code. Runtime validation is pending; no pass or coverage percentage is claimed.
