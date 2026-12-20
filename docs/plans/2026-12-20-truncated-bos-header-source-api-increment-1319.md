# Increment 1319 — Truncated BOS header through ParseSource

- Date: 2026-12-20
- Branch: main
- Workstream: PS-001 — Lexer and structural parser
- Status: regression coverage committed; execution pending

## Review
The Lexer already has a detailed truncated-BOS-header matrix for all four token encodings. Parser integration tests cover malformed BOS object records, but the public ParseSource end-to-end group did not directly assert a truncated envelope header after earlier valid source and a CRLF line transition. This increment fills that API-boundary gap without duplicating the lower-level Lexer matrix.

## Changes
- [x] Extend the existing TestParseSourceEndToEnd in parser/parser_test.go.
- [x] Add a CRLF comment, valid ASCII integer 17, and a BOS marker with only one byte of its required normal header.
- [x] Assert ParseSource returns nil Program.
- [x] Assert the original *lexer.LexError is preserved at offset 13, line 3, column 1 and its message identifies a truncated binary object sequence header.
- [x] Keep the test in the existing Parser test file; no new test file.
- [ ] Run gofmt and focused Parser test.
- [ ] Run go test ./..., race, vet, fuzz, and Parser/Lexer coverage.
- [ ] Confirm CI execution and repair demonstrated failures.

## Validation
Test commit: ac98697882aab970b282c04b036fe9529c7b2412.
No local Go execution is available; no test pass is claimed. Go CI #3478 (50580556731) was cancelled without logs. No workflow run was returned for this increment's test commit at archive time.

## Acceptance
The public ParseSource API rejects a truncated BOS envelope after earlier valid source and preserves the correct BOS-start diagnostic position across CRLF.

## Post-archive CI follow-up
Go CI #3479 (run 50580739645), test job 156073111758, is queued for the test commit; no result is available yet.
