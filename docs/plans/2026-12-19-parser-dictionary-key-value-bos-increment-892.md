# Increment 892 — BOS operands in dictionary key and value positions

- [x] Inspect current `main` and existing dictionary/BOS source regressions.
- [x] Archive this increment plan before implementation.
- [ ] Add a `ParseSource` regression with separate BOS envelopes occupying dictionary key and value operand positions.
- [ ] Verify dictionary operand order and retain both BOS wrappers as independent array nodes.
- [ ] Verify each BOS envelope's source span and distinct decoded primitive values.
- [ ] Verify the closing dictionary delimiter and following ASCII sibling parse correctly.
- [ ] Keep the test in `parser/parser_test.go`; do not add a test file.
- [ ] Update this plan, `DEVELOPMENT_STATUS.md`, `docs/DEVELOPMENT_PLAN.md`, and `docs/DEVELOPMENT_LOG.md`.
- [ ] Inspect CI; missing or failing infrastructure must not block development.
- [ ] Do not claim gofmt or Go tests ran unless an execution environment is available.

## Completion
Implementation/source assertions: pending. Runtime validation: pending. CI: pending.
