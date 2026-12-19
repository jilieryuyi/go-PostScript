# Increment 729 — mixed-newline composite opener token fidelity

**Date:** 2026-12-19  
**Branch:** main  
**Status:** Test implementation committed; runtime validation pending.

## Context
Existing tests cover exact spans for selected composite openers, while arbitrary-token fuzzing validates token matching under generated streams. This increment adds a compact source-driven regression spanning all three ASCII composite kinds under mixed newline conventions.

## Scope
- Parse one source containing nested Array, Procedure, and Dictionary objects with CRLF and LF separators.
- Recursively compare every composite node's complete opening token against the exact lexer token at that offset.
- Check source-slice/token-text agreement and expected root/composite counts.
- Keep the test in parser/parser_test.go; do not add production code without a reproduced defect.

## Completion checklist
- [x] Plan recorded before implementation.
- [x] Test added to existing Parser test file.
- [x] No new test file or production changes.
- [ ] gofmt and focused test executed.
- [ ] go test ./parser and go test ./... executed.
- [ ] race, fuzz, vet, and coverage executed.
- [ ] CI reviewed independently.

## Validation
GitHub repository operations do not execute Go code. Runtime validation is pending; no pass or coverage percentage is claimed.
