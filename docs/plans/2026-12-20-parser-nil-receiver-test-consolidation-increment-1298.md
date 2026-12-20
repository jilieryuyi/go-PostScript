# Increment 1298 — Consolidate Parser nil-receiver regressions

- Date: 2026-12-20
- Branch: main
- Workstream: PS-001 — Parser validation and defensive entry points
- Status: regression organization updated; execution and CI verification pending

## Evidence
Go CI #3455 (run 50576976168) remained queued at inspection. Parser pointer receiver audit confirmed `current()` and `endPosition()` already guard nil receivers and have explicit boundary coverage. The nil-receiver regression for `parseTokens` had been added as a separate test despite an existing table-driven internal-entry-point suite.

## Tasks
- [x] Check CI #3455; queued is not a test result.
- [x] Audit Parser pointer-receiver helpers for nil guards and existing coverage.
- [x] Add parseTokens to TestParserInternalEntryPointsRejectNilReceiver.
- [x] Remove redundant standalone parseTokens nil test.
- [x] Keep all related tests in parser/parser_test.go.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and coverage.
- [ ] Confirm final CI and repair demonstrated failures.

## Acceptance criteria
- All internal parsing entry points are checked in one table-driven nil-receiver suite.
- parseTokens nil receiver returns nil Program and SyntaxError, without panic.
- No redundant test function remains.
- No test pass is claimed without execution evidence.
