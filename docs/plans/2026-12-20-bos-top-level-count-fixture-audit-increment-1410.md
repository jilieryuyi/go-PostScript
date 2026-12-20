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
- [ ] 1410.5 Commit the narrow fix to `main`, then inspect the replacement CI run, all executed steps, and logs.
- [ ] 1410.6 Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md` with evidence-based completion markers.
- [ ] 1410.7 Reconcile Increment 1409 status against current CI; do not mark its CI validation complete unless a run actually executes and passes.

## Constraints
- Work on `main` only.
- Keep all Parser tests in `parser/parser_test.go`; do not add test files.
- Preserve 100% Lexer/Parser Go statement coverage.
- Never report queued or cancelled CI as passing.


## Progress checkpoint
- Source correction committed as 3f9f04d.
- CI #3586 (50605572755) is queued; no test pass is claimed until its job executes.
