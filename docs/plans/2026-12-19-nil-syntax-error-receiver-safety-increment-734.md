# Increment 734 — nil SyntaxError receiver safety

**Date:** 2026-12-19  
**Branch:** main  
**Status:** Implementation committed; runtime validation pending.

## Audit finding
The Parser API audit found that `SyntaxError.Error()` dereferenced its pointer receiver without a nil guard. A typed nil `*SyntaxError` therefore panicked when its Error method was invoked. This was inconsistent with the defensive nil-receiver handling already present on Parser entry points.

## Scope
- Make `(*SyntaxError)(nil).Error()` return the stable diagnostic `parser: <nil>` rather than panic.
- Add a focused regression test to the existing `parser/parser_test.go`.
- Preserve formatting for all non-nil SyntaxError values.
- No new test file; no broader parser behavior changes.

## Completion checklist
- [x] Audited public Parser entry points and SyntaxError formatting.
- [x] Added nil-receiver guard to SyntaxError.Error.
- [x] Added a focused nil-receiver regression test.
- [x] Preserved existing non-nil source-position formatting.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run go test ./parser, go test ./..., race, vet, and coverage when a runnable Go environment is available.
- [ ] Review CI independently; runner failures do not block subsequent work.

## Validation
GitHub repository operations do not execute Go code. No test, formatting, race, vet, or coverage pass is claimed.
