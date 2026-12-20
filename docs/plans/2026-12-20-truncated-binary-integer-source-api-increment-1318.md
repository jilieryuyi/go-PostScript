# Increment 1318 — Truncated binary integer through ParseSource

- Date: 2026-12-20
- Branch: main
- Workstream: PS-001 — Lexer and structural parser
- Status: regression coverage committed; execution pending

## Review
The public ParseSource end-to-end group already covers unassigned binary markers. This increment exercises a distinct failure path: a recognized binary integer marker whose payload is truncated, following a valid ASCII root and a CRLF comment. It checks both all-or-nothing AST construction and byte/line/column diagnostics at the mixed text/binary boundary.

## Changes
- [x] Extend the existing TestParseSourceEndToEnd in parser/parser_test.go.
- [x] Add a CRLF comment, valid integer 17, type-132 binary integer marker, and only two payload bytes where four are required.
- [x] Assert ParseSource returns nil Program.
- [x] Assert the original *lexer.LexError is preserved at offset 12, line 2, column 3 with diagnostic \`truncated binary token 132: need 4 payload bytes\`.
- [x] Keep the test in the existing Parser test file; no new test file.
- [ ] Run gofmt and focused Parser test.
- [ ] Run go test ./..., race, vet, fuzz, and Parser/Lexer coverage.
- [ ] Confirm CI execution and repair demonstrated failures.

## Validation
Test commit: ed51f9b9551768838b0d43dedd83c60c624f23fc.
No local Go execution is available; no test pass is claimed. Go CI #3477 (50580435974) was cancelled without logs. No workflow run was returned for this increment's test commit at archive time.

## Acceptance
The ParseSource public API explicitly preserves truncated binary-token errors and rejects partial programs across a CRLF/text-to-binary boundary.

## Post-archive CI follow-up
Go CI #3478 (run 50580556731) was subsequently associated with the test commit. Its test job is queued; no test result is available yet.
