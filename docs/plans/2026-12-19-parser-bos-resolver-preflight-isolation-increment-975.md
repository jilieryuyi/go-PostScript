# Increment 975 — BOS resolver preflight isolation

- [x] Add a consolidated Parser regression proving a malformed later top-level BOS record is rejected during resolver-free preflight.
- [x] Assert no earlier encoded-name resolver callback occurs before the entire BOS root set validates.
- [x] Assert parser cursor and nesting depth remain unchanged after preflight failure.
- [x] Keep the test in the existing `parser/parser_test.go`; do not add a test file.
- [x] Update `docs/DEVELOPMENT_PLAN.md`, `docs/DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md` with completion markers and commit references.
- [ ] Observe current-HEAD Go CI and Runner Diagnostic; inspect job steps/logs and fix actionable code/test failures.
- [ ] Run gofmt, focused Parser tests, full tests, race, fuzz, and coverage when a runnable Go environment is available. Do not claim unexecuted checks passed.

## Rationale

BOS parsing performs a resolver-free validation pass before materialization. A malformed later root must not allow resolver callbacks from an earlier root to escape before the sequence is rejected. This protects callback isolation and parse failure atomicity.

## Verification

Regression source committed in `parser/parser_test.go` (`2d80c6f`). Runtime execution is not available through the GitHub editing connection. Current-HEAD Go CI / Runner Diagnostic results are being checked; no pass claim.
