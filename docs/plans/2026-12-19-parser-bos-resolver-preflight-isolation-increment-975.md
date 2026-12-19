# Increment 975 — BOS resolver preflight isolation

- [ ] Add a consolidated Parser regression proving a malformed later top-level BOS record is rejected during resolver-free preflight.
- [ ] Assert no earlier encoded-name resolver callback occurs before the entire BOS root set validates.
- [ ] Assert parser cursor and nesting depth remain unchanged after preflight failure.
- [ ] Keep the test in the existing `parser/parser_test.go`; do not add a test file.
- [ ] Update `docs/DEVELOPMENT_PLAN.md`, `docs/DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md` with completion markers and commit references.
- [ ] Observe current-HEAD Go CI and Runner Diagnostic; inspect job steps/logs and fix actionable code/test failures.
- [ ] Run gofmt, focused Parser tests, full tests, race, fuzz, and coverage when a runnable Go environment is available. Do not claim unexecuted checks passed.

## Rationale

BOS parsing performs a resolver-free validation pass before materialization. A malformed later root must not allow resolver callbacks from an earlier root to escape before the sequence is rejected. This protects callback isolation and parse failure atomicity.

## Verification

Pending implementation and current-HEAD CI.
