# Increment 895 — Dictionary EOF after nested BOS resolution

- [x] Re-read current `main`, dictionary/composite rollback code, and adjacent BOS failure tests.
- [x] Archive this plan before implementation.
- [ ] Add a regression with a dictionary containing an array and valid Type 3 BOS name, but no dictionary closing delimiter before EOF.
- [ ] Assert the valid nested BOS Resolver callback occurs exactly once.
- [ ] Assert unterminated-dictionary error is positioned at EOF and Program is nil.
- [ ] Assert dictionary cursor/depth roll back to entry state and repeated Parse returns cached error without callbacks.
- [ ] Keep test in `parser/parser_test.go`.
- [ ] Update this plan, status, total plan, and development log.
- [ ] Inspect CI; no runs must not block progress.
- [ ] Do not claim runtime validation unless actually executed.

## Completion
Implementation: pending. Runtime validation: pending. CI: pending.
