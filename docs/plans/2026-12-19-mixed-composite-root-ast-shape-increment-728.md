# Increment 728 — mixed composite root AST shape parity

**Date:** 2026-12-19  
**Branch:** main  
**Status:** Implementation committed; runtime validation pending.

## Context
Increment 727 added legal nested closure permutations and an outer Dictionary EOF boundary. This increment complements that work by checking recursive AST shape from Array and Procedure roots, without duplicating the prior Dictionary-root scenarios.

## Scope
1. Add focused Array-root and Procedure-root mixed-composite fixtures.
2. Assert root and child node kinds, recursive child order, representative integer values, Procedure executable state, and non-empty root source spans.
3. Keep all Parser tests together in parser/parser_test.go.
4. Avoid production changes unless tests expose a reproducible defect.

## Completion checklist
- [x] Plan recorded before implementation.
- [x] Tests added to the existing Parser test file.
- [x] No new test file.
- [x] No production changes.
- [ ] gofmt and focused Parser tests executed.
- [ ] go test ./parser and go test ./... executed.
- [ ] race, fuzz, vet, and coverage executed.
- [ ] CI reviewed; runner failures do not block continued development.

## Validation
GitHub file operations do not execute Go code. Runtime validation is pending; no test pass or coverage percentage is claimed.
