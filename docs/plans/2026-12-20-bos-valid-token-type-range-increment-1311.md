# Increment 1311 — BOS valid token-type range boundary coverage

- Date: 2026-12-20
- Branch: main
- Workstream: PS-001 — Lexer and structural parser
- Status: test cases committed; execution pending

## Scope
Cover the complete valid BOS sequence token type range (128–131) at the extended-header boundary, alongside the already present invalid lower/upper boundary cases.

## Tasks
- [x] Inspect the implementation and existing Parser envelope metadata test table.
- [x] Add cases for token types 129, 130, and 131 with TopLevelCount 256 and TotalSize 8.
- [x] Keep the additions in the existing `parser/parser_test.go` test function.
- [x] Preserve existing type 128 success and types 127/132 rejection cases.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and Parser/Lexer coverage.
- [ ] Confirm GitHub Actions and repair any demonstrated failure.

## Validation
Test commit: `0ae1962a5c9bdaf7b4fc2f329377a8094d49f6a7`.
No local Go execution is available in this environment; no test pass is claimed. Initial push-run lookup returned no workflow run, so CI must be checked again after propagation.

## Acceptance
All token types 128, 129, 130, and 131 must be accepted at the exact 8-byte extended-header boundary, while invalid values outside the supported range remain rejected. All related tests stay grouped in the Parser module test file.

## CI follow-up
- Go CI #3471 (`50579556956`) was created for the test commit; test job #156069442768 remains queued with no steps/logs.
- Earlier Go CI #3470 (`50579269657`) is now cancelled, not failed.
- Test results remain pending; no local test pass is claimed.
