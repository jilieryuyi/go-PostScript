# Increment 1313 — Lexer.All partial-result error contract

- Date: 2026-12-20
- Branch: main
- Workstream: PS-001 — Lexer and structural parser
- Status: regression test committed; execution pending

## Rationale
Lexer.All accumulates tokens internally but must return nil rather than a partial token slice if a later token produces a lexical error. This public API behavior is useful to callers that require an all-or-error scan result.

## Changes
- [x] Add a source containing a valid integer followed by an unexpected closing delimiter.
- [x] Assert All returns a nil token slice on failure.
- [x] Assert the error remains a typed *LexError with the expected diagnostic.
- [x] Assert the scanner cursor remains at the offending byte boundary.
- [x] Keep the test in lexer/lexer_test.go; no new test file.
- [ ] Run gofmt and the focused test.
- [ ] Run go test ./..., race, vet, fuzz, and Parser/Lexer coverage.
- [ ] Confirm CI execution and fix demonstrated failures.

## Validation
Test commit: `a2fc6c2e8d9c80e0337df3d032feadaa07d8f69e`.
No local Go execution is available; no test pass is claimed. No workflow run was returned for this commit at archive time. Go CI #3471 for increment 1311 is cancelled.

## Acceptance
All returns nil tokens plus a typed lexical error after a partial scan failure, and related coverage remains grouped in lexer/lexer_test.go.


## Post-archive correction (Increment 1314)
A follow-up review found that the Increment 1313 test commit had appended a second function with the same test name as an existing consolidated test. Increment 1314 removes the duplicate and strengthens the original test in place with exact diagnostic and final cursor assertions. The corrected test source is committed as 1f1cca9d864a94facd28dd76a79b7511eb1235d7. The earlier Increment 1313 test commit a2fc6c2e8d9c80e0337df3d032feadaa07d8f69e triggered Go CI #3473 (50579811729), but its test job was cancelled before producing logs; no test pass is claimed.
