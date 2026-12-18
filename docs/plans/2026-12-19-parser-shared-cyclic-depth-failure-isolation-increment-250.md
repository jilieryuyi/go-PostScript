# Increment 250 — shared cyclic roots with depth and failure isolation

## Goal
Verify different-depth entry paths into one shared cyclic component remain independent when one traversal exceeds the depth budget.

## Scope
- Add focused coverage to the existing `parser/parser_test.go`.
- Build shallow and deep roots that converge on the same mutual-cycle records.
- Verify both roots expand at the exact depth boundary.
- Reuse one reference-path map across deep failure and shallow success; assert failure unwinds only its own marks and preserves a pre-existing caller mark.
- Repeat the sequence to verify stable errors and successful retries.
- No production changes were required.

## Checklist
- [x] Audit existing root isolation and depth-boundary coverage.
- [x] Identify missing shared-cycle, different-depth, failure-then-success combination.
- [x] Add focused regression coverage.
- [x] Update cumulative development records.
- [x] Verify commit and CI state.

## Validation
- Test source and documentation were re-read from the committed `main` branch.
- Runtime Go validation (gofmt, focused/full tests, Race, Vet, coverage) was not executed in this environment.
- No GitHub workflow run was returned for the verified commit; CI status is unknown.

## Status
Implementation and documentation archived; runtime validation pending.
