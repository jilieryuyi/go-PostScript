# Increment 730 — top-level unexpected composite closer matrix

**Date:** 2026-12-19  
**Branch:** main  
**Status:** Test implementation committed; runtime validation pending.

## Context
The parser handles all three composite closing token kinds in the same top-level error branch. Existing source-position coverage exercised an Array closer, leaving Procedure and Dictionary closers without equivalent direct regression cases.

## Scope
- Test ArrayEnd, ProcedureEnd, and DictionaryEnd after a valid top-level atom.
- Assert exact diagnostic text and lexer-derived position.
- Assert the parser leaves the offending token unconsumed, returns no partial Program, unwinds depth, and caches the same error on repeated Parse.
- Keep the tests in parser/parser_test.go; no production change absent a reproduced defect.

## Completion checklist
- [x] Plan recorded before implementation.
- [x] Table-driven test added to existing Parser test file.
- [x] No new test file or production changes.
- [ ] gofmt and focused test executed.
- [ ] go test ./parser and go test ./... executed.
- [ ] race, fuzz, vet, and coverage executed.
- [ ] CI reviewed independently.

## Validation
Repository file operations do not execute Go code. Runtime validation is pending; no test pass is claimed.
