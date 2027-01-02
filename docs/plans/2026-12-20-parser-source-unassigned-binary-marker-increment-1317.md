# Increment 1317 — Parser source API and unassigned binary marker

- Date: 2026-12-20
- Branch: main
- Workstream: PS-001 — Lexer and structural parser
- Status: regression coverage committed; execution pending

## Review
The Parser source API already covered ASCII lexical failures and malformed BOS sequences. This increment adds a direct end-to-end assertion for an unassigned binary token marker after a valid top-level root, linking the binary marker diagnostic to ParseSource's all-or-nothing Program contract.

## Changes
- [x] Extend the existing TestParseSourceEndToEnd in parser/parser_test.go.
- [x] Use source bytes containing integer 17, unassigned binary marker 147, then a valid integer suffix.
- [x] Assert ParseSource returns nil Program rather than publishing the valid earlier root.
- [x] Assert the error remains *lexer.LexError at offset 2, line 1, column 3 with message `unassigned binary token type 147`.
- [x] Keep the test in the existing Parser test file; no new test file.
- [ ] Run gofmt and focused Parser test.
- [ ] Run go test ./..., race, vet, fuzz, and Parser/Lexer coverage.
- [ ] Confirm CI execution and repair demonstrated failures.

## Validation
Test commit: 3b2dcde976ede43beb0d38ba2d8f7f58dc4a7ce3.
No local Go execution is available; no test pass is claimed. Go CI #3476 (`50580236033`) was cancelled without logs. No workflow run was returned for this increment's test commit at archive time.

## Acceptance
The public Parser source API explicitly preserves an unassigned binary-marker LexError and does not return a partial AST after a previously valid root.
