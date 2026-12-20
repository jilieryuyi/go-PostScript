# Increment 1410 — BOS top-level count fixture audit

Date: 2026-12-20
Branch: `main`

## Goal
Correct a deterministic inconsistency in the existing Parser BOS name-attribute regression fixture. The Parser rejects a BOS payload when `TopLevelCount` exceeds the number of object records; the fixture declares 8 roots but provides 6 records and later asserts 6 AST children.

## Planned work
- [x] 1410.1 Recheck CI #3585 and confirm its exact execution state before changing source.
- [x] 1410.2 Inspect the BOS validation guard and the grouped regression fixture; verify the mismatch directly from source.
- [x] 1410.3 Corrected only fixture TopLevelCount from 8 to 6 in parser/parser_test.go; production code unchanged.
- [x] 1410.4 Single-literal edit preserves gofmt formatting; resulting diff inspected.
- [x] 1410.5 Committed the narrow fixture correction to main as 3f9f04d; replacement CI #3586 is confirmed queued but has no runner steps/logs yet.
- [x] 1410.6 Updated this plan plus DEVELOPMENT_PLAN.md, DEVELOPMENT_STATUS.md, and DEVELOPMENT_LOG.md with evidence-based completion markers.
- [x] 1410.7 Reconciled Increment 1409: code/test changes complete, CI validation still pending because #3584/#3585 did not execute.

## Constraints
- Work on `main` only.
- Keep all Parser tests in `parser/parser_test.go`; do not add test files.
- Preserve 100% Lexer/Parser Go statement coverage.
- Never report queued or cancelled CI as passing.


## Progress checkpoint
- Source correction committed as 3f9f04d.
- CI #3586 (50605572755) is queued; no test pass is claimed until its job executes.


## Current CI checkpoint — 2026-12-20
- Run #3586 / ID 50605572755 remains queued; its only job (156150005618) is queued with no steps or logs.
- No test, race, coverage, fuzz, or vet result is available yet. CI validation item remains open pending runner execution.
