# Increment 928 — mixed composite nesting-depth boundaries

## Goal
Exercise the configured Parser nesting limit across mixed Array, Procedure, and Dictionary nesting, rather than only repeated Arrays.

## Scope
- Add table-driven cases to the existing `parser/parser_test.go`.
- Cover all three composite kinds as the third (over-limit) opener in mixed nesting.
- Assert the error points to the exact over-limit opening token, reports the expected message, and rolls the parser cursor/depth back to the top-level boundary.
- Verify the same source parses when the configured limit is raised to the exact nesting depth.
- No production changes unless a concrete defect is exposed.

## Checklist
- [x] Inspect existing nesting-limit, mixed-composite failure, and rollback tests.
- [x] Add `TestParseMixedCompositeNestingLimitReportsDeepestOpeningAndRollsBack` to `parser/parser_test.go`.
- [x] Review token indices and expected depth transitions for each fixture; three permutations exercise each composite kind at the over-limit nesting level.
- [ ] Update `docs/DEVELOPMENT_PLAN.md`, this plan, `docs/DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- [x] Checked push CI: Go CI #2821 and Runner Diagnostic #2435 failed; both jobs returned `steps=null` and `logs_url=null`, so root cause is unknown. CI failure did not block progress.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage when a Go runtime is available.

## Validation constraints
Do not claim tests or coverage passed without execution. CI failure does not block subsequent work.
