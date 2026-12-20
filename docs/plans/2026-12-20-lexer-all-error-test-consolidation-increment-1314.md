# Increment 1314 — Consolidate Lexer.All error-contract coverage

- Date: 2026-12-20
- Branch: main
- Workstream: PS-001 — Lexer and structural parser
- Status: duplicate test removed; original test strengthened; execution pending

## Findings
A source re-review showed that the repository already had TestLexerAllDiscardsPartialTokensOnLexicalError near the beginning of lexer/lexer_test.go. Increment 1313's appended function used the same name, creating a duplicate declaration and invalid test source. The previous increment's archive has been amended with a correction note for auditability.

## Changes
- [x] Remove the duplicate appended test function.
- [x] Strengthen the existing consolidated test instead: assert nil partial tokens, typed *LexError, exact message, error position, and final lexer cursor.
- [x] Keep coverage in lexer/lexer_test.go; no new test file.
- [x] Append correction details to the Increment 1313 archive.
- [ ] Run gofmt and focused Lexer test.
- [ ] Run go test ./..., race, vet, fuzz, and Parser/Lexer coverage.
- [ ] Confirm CI execution and repair demonstrated failures.

## Validation
Correction commit: 1f1cca9d864a94facd28dd76a79b7511eb1235d7.
No local Go execution is available; no test pass is claimed. The prior Increment 1313 test commit triggered Go CI #3473 (50579811729), whose test job was cancelled without logs. No workflow run was returned for the correction commit at archive time.

## Acceptance
There is one consolidated All-error test function, with stronger assertions for the documented all-or-error behavior and scanner cursor state.
