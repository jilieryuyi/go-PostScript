# Increment 1297 — Nil-safe Parser token traversal

- Date: 2026-12-20
- Branch: main
- Workstream: PS-001 — Parser validation and failure boundaries
- Status: guard and regression committed; execution and CI verification pending

## Evidence
Inspection of parser/parser.go shows Parse, parse, parseObject, parseComposite, and parseDictionary explicitly reject nil receivers. parseTokens did not, and its first dereference of p.pos would panic for a nil receiver. CI #3453 (run 50576805236) was still queued at inspection.

## Tasks
- [x] Check CI #3453 status; queued is not a test result.
- [x] Add a nil-receiver guard to parseTokens returning a SyntaxError with message "nil parser".
- [x] Add TestParseTokensRejectsNilReceiver in parser/parser_test.go.
- [x] Keep all tests in the existing Parser test file.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and coverage.
- [ ] Confirm final CI and fix any demonstrated failures.

## Acceptance criteria
- Calling parseTokens on a nil *Parser returns a nil Program and a SyntaxError.
- No panic occurs.
- Test remains grouped with Parser tests.
- No validation pass is claimed without execution evidence.
